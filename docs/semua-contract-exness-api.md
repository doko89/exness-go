# Semua Contract di exness-api.com — Katalog Lengkap API

> Dokumen ini ditulis dari sumber primer resmi: lima file OpenAPI YAML publik di `https://www.exness-api.com/openapi/` ditriangulasi dengan `sitemap.xml` (162 URL), `llms.txt`, dan 86 halaman `/reference/` yang diambil langsung pada 14 Desember 2026. Judul, versi, path, dan skema di bawah disalin dari file-file tersebut; ringkasan aturan ditulis ulang dengan kata sendiri.

**Cara membaca:** Bagian 1 adalah inventaris bukti (bukti kelengkapan). Bagian 2 adalah kontrak bersama (tanda tangan request). Bagian 3–7 adalah kontrak per API: tabel semua operasi, lalu detail tiap operasi (parameter, body, response). Bagian 8 khusus membahas *trading contract* (spesifikasi instrumen). Lampiran memuat daftar URL dan nama skema agar tidak ada yang terlewat.

## Ringkasan Eksekutif

Situs `exness-api.com` adalah portal developer Exness. “Contract” di situs ini adalah kontrak API yang diterbitkan sebagai OpenAPI YAML resmi, bukan daftar simbol trading statis. Ada **5 kontrak API** dan **81 operasi** di dalamnya: Trading 16 operasi, Host Discovery 1, Accounts 3, Partnership 58, dan Payments 3. Angka 81 ini cocok persis dengan 81 halaman operasi di `/reference/` (86 URL `/reference/` di sitemap dikurangi 5 halaman overview). Daftar simbol/instrumen trading **tidak diterbitkan sebagai halaman statis**; daftar itu dikembalikan saat runtime oleh `GET /v1/configuration/accounts/{account_id}/instruments` per akun, dan spesifikasinya oleh `GET /v1/configuration/accounts/{account_id}/instruments/{instrument}/conditions`. Bentuk kontraknya (field-fieldnya) didokumentasikan lengkap di Bagian 8.

**Keyakinan: Tinggi** untuk inventaris 5 file, 81 operasi, dan isi tiap operasi, karena tiga sumber independen (YAML resmi, sitemap, llms.txt/halaman reference) saling menguatkan. **Keyakinan: Sedang** untuk aturan bisnis tambahan dari halaman guide, karena guide adalah sumber sekunder dibanding YAML.

## 1. Pertanyaan, Ruang Lingkup, dan Bukti Kelengkapan

**Pertanyaan inti:** apa saja semua contract yang ada di `https://www.exness-api.com/`, tanpa terkecuali?

**Asumsi yang ditetapkan eksplisit** (karena kata “contract” ambigu):

1. *API contract* — spesifikasi endpoint resmi yang diterbitkan situs (OpenAPI YAML + halaman `/reference/`). Ini cakupan utama, Bagian 2–7.
2. *Trading contract* — spesifikasi instrumen (contract specs) yang menjadi isi response endpoint instrumen. Ini dicakup di Bagian 8 beserta batasannya.
3. Di luar cakupan: panduan naratif (`/guides/`, `/get-started/`), changelog, dan halaman MCP/AI-agents. Halaman-halaman itu tidak berisi kontrak operasi baru; yang relevan (signing, formula, runtime) diringkas dari YAML dan guide terkait.

| Bukti | Nilai | Sumber |
|---|---:|---|
| URL di `sitemap.xml` | 162 | [2] |
| URL `/reference/` di sitemap | 86 | [2] |
| Halaman overview di `/reference/` (bukan operasi) | 5 | [2] |
| Halaman operasi di `/reference/` | 81 | [1][2] |
| File OpenAPI YAML resmi | 5 | [3]–[7] |
| Total operasi di 5 YAML | 81 | [3]–[7] |
| Link `/reference/` di `llms.txt` | 82 (78 operasi + 4 overview: Trader, Account, Partner, Payments; 4 URL sitemap tidak tercantum, lihat §9) | [8] |

### 1.1 Lima file kontrak resmi

| # | Kontrak | Judul di YAML | Versi | File | Operasi | Skema |
|---:|---|---|---|---|---:|---:|
| 1 | Trading (Trader API) | Exness Trader API | 1.0.2 | [trading.public.yaml](https://www.exness-api.com/openapi/trading.public.yaml) | 16 | 89 |
| 2 | Host Discovery | Exness Host Discovery API | 1.0.0 | [host-discovery.public.yaml](https://www.exness-api.com/openapi/host-discovery.public.yaml) | 1 | 3 |
| 3 | Accounts (Account API) | Exness Account API | 1.0.0 | [account.public.yaml](https://www.exness-api.com/openapi/account.public.yaml) | 3 | 10 |
| 4 | Partnership (Partner API) | Exness Partner API | 1.1.0 | [partnership.public.yaml](https://www.exness-api.com/openapi/partnership.public.yaml) | 58 | 40 |
| 5 | Payments | Exness Payments API | 1.0.0 | [payments.public.yaml](https://www.exness-api.com/openapi/payments.public.yaml) | 3 | 12 |

Kelima file dimuat/diubah di server pada 11 Desember 2026 (header `Last-Modified` yang sama untuk kelimanya) [3]–[7]. Snapshot `llms-full.txt` bertanggal 19 November 2026 [9], jadi YAML adalah sumber yang lebih baru. Salinan persis kelima YAML disimpan di folder [`openapi/`](openapi/) di samping dokumen ini agar pengembangan Go dapat bekerja offline dari kontrak yang sama persis.

## 2. Kontrak Bersama: Tanda Tangan Request dan Aturan Umum

Kelima API memakai skema keamanan yang sama: header `EXN-*` dengan tanda tangan Ed25519. Di OpenAPI, header ini dimodelkan sebagai *security schemes*, bukan parameter operasi biasa. Nama skemanya: `ExnApiKeyAuth`, `ExnTimestampAuth`, `ExnDataAuth`, `ExnSignatureAuth`, `ExnSignVersionAuth`, dan (khusus Trading, Accounts, Payments, Host Discovery) `ExnIdempotencyKeyAuth`. Partnership tidak memakai `ExnIdempotencyKeyAuth` — lihat catatan di bawah. [3]–[7]

### 2.1 Header wajib pada setiap request bertanda tangan

| Header | Isi |
|---|---|
| `EXN-API-KEY` | Public API key, misalnya `exnsk-live-example` pada contoh YAML |
| `EXN-TIMESTAMP` | Unix time dalam milidetik; harus dekat dengan waktu server; buat signature baru untuk setiap request |
| `EXN-SIGN-VERSION` | Harus `1` |
| `EXN-DATA` | Payload JSON yang ditandatangani, di-encode base64url **tanpa** padding `=` |
| `EXN-SIGN` | Signature Ed25519 atas **byte payload EXN-DATA yang sudah di-decode** (bukan atas string base64url-nya), base64url tanpa padding |
| `EXN-IDEMPOTENCY-KEY` | Lihat §2.3 — berbeda antar-API |

### 2.2 Payload yang ditandatangani (`EXN-DATA` ter-decode)

Objek JSON dengan field: `api_key` (sama dengan `EXN-API-KEY`), `idempotency_key` (sama dengan `EXN-IDEMPOTENCY-KEY`; string kosong untuk GET bertanda tangan), `timestamp` (angka, sama dengan `EXN-TIMESTAMP`), `sign_version` (`1`), `method` (HTTP method huruf besar), `path` (path **beserta query string persis seperti dikirim**), dan `body_hash` (SHA-256 atas body request, base64url tanpa padding; untuk request tanpa body dipakai hash SHA-256 string kosong). Query string tidak boleh diurutkan ulang atau di-encode ulang setelah ditandatangani, dan parameter query duplikat ditolak. [3]–[7]

### 2.3 Perbedaan idempotency antar-API (penting, mudah tertukar)

| API | Nilai `idempotency_key` di payload | Konsekuensi |
|---|---|---|
| Trading, Accounts, Payments, Host Discovery | Sama dengan header `EXN-IDEMPOTENCY-KEY`; kosong untuk GET | Write dapat di-retry aman dengan kunci yang sama |
| Partnership | **Selalu string kosong** (field reserved) | Write lain selain transfer EXD **tidak** memakai kunci idempotency; setelah hasil write tidak diketahui, baca dulu state resource sebelum retry. Transfer EXD memakai field body `operation_uid` untuk identifikasi retry |

### 2.4 Host dan server

- Accounts dan Host Discovery: request dikirim langsung ke host HTTPS yang ditampilkan widget DNS di Key Management. Host Discovery **tidak** dikirim ke Access Point akun; fungsinya justru mengembalikan Access Point itu. [6][7]
- Trading: request dikirim ke Access Point akun yang diperoleh dari Host Discovery (atau dari widget DNS). Alur lengkapnya di guide *Access Point / Host Discovery* [10].
- Partnership: server YAML adalah `https://{api_host}` dengan variabel `api_host` placeholder `<your-api-host>` — host diisi dari kredensial Partnership. [5]
- Payments: host mengikuti kredensial Payments yang diberikan; akun yang tidak tersedia untuk API key dilaporkan sama dengan akun yang tidak ada (`ACCOUNT_NOT_FOUND`). [4]

### 2.5 Format tanggal dan angka

- Nilai tanggal-waktu absolut dikembalikan dalam UTC, format ISO 8601 dengan offset eksplisit, contoh `2026-03-16T12:54:30+00:00`. Filter laporan Partnership boleh menerima tanggal saja bila skema endpoint menyatakan demikian. [3]–[7]
- Nilai monetari pada Partnership boleh berupa string atau angka sesuai skema tiap operasi; parser disarankan memperlakukan nilai monetari sebagai decimal, bukan float biner. [5]

### 2.6 Model error

Ada dua envelope error di portal ini. **Envelope numerik** (umum, untuk auth dan pemrosesan request): `{"code": <angka>, "error_message": "<NAMA_STABIL>", "description": "<opsional>"}` — contoh `1001` / `AUTH_INVALID_SIGNATURE` (401). **Envelope string-code** (khusus error operasi Partnership): `{"code": "ValidationError", "message": "...", "details": [...]}`. Kontrak stabilnya adalah HTTP status + `code`/`error_message`; teks pesan boleh berubah dan tidak boleh dicocokkan persis. [5]

| Code string (Partnership) | HTTP | Arti singkat | Retry? |
|---|---:|---|---|
| `ValidationError` | 400 | Validasi gagal | Tidak, perbaiki request |
| `NotUnique` | 400 | Nilai campaign/link bentrok dengan yang sudah ada | Tidak, pilih nilai lain atau baca yang ada |
| `ManyItems` | 400 | Batas campaign/link tercapai | Tidak, sampai batas selesai |
| `AuthenticationFailed` | 401 | Request ditolak setelah autentikasi | Tidak |
| `PermissionDenied` | 403 | Tidak punya izin operasi/resource | Tidak |
| `NotFound` | 404 | Resource tidak ada untuk partner ini | Tidak |
| `Throttled` | 429 | Rate limit operasi Partnership | Ya, tunggu + backoff, hormati `Retry-After` |
| `Error` | 500 | Service wajib gagal menyelesaikan request | Hanya bila aman |
| `ServiceTransportError` | 504 | Service wajib tidak terjangkau/timeout | Ya, backoff eksponensial; write tak dikenal dibaca dulu |

| Code numerik | `error_message` | HTTP | Arti singkat |
|---:|---|---:|---|
| 1 | `SYSTEM_BAD_GATEWAY` | 502 | Gateway gagal ke service |
| 2 | `SYSTEM_TEMPORARY_UNAVAILABLE` | 503 | Service tidak tersedia sementara / deadline lewat |
| 3 | `SYSTEM_INTERNAL_ERROR` | 500 | Error internal tak terduga |
| 1000 | `AUTH_INVALID_API_KEY` | 401 | API key tidak valid/kedaluwarsa/dicabut/di luar IP yang diizinkan |
| 1001 | `AUTH_INVALID_SIGNATURE` | 401 | Signature atau timestamp tidak valid |
| 1002 | `AUTH_FORBIDDEN` | 403 | Scope operasi Partnership tidak ada |
| 1003 | `AUTH_RATE_LIMIT` | 429 | Rate limit autentikasi |
| 3001 | `REQUEST_INVALID_PARAMETERS` | 400 | Header/data bertanda tangan tidak konsisten |

Error numerik khusus API lain (dari deskripsi YAML masing-masing): Payments memakai nama stabil seperti `AUTH_PERMISSION_DENIED`, `ACCOUNT_NOT_FOUND`, dan `TRANSFER_NOT_FOUND` untuk kasus scope [4]; Accounts memakai `code` numerik + `error_message` pada HTTP 400, atau `code` string + `message` bila penolakan berupa string [6]; Trading dan Host Discovery menyatakan klien harus memakai `code` dan `error_message` sebagai kontrak stabil. [3][7] Tabel Partnership di atas adalah satu-satunya tabel error lengkap yang diterbitkan in-line di YAML; API lain mendefinisikan error per-operasi pada field `responses` (tercantum di detail tiap operasi, Bagian 3–7).

## 3. Trading (Trader API) — Exness Trader API v1.0.2

File kontrak: [trading.public.yaml](https://www.exness-api.com/openapi/trading.public.yaml) [3]

**Servers:** `/`

**Tags:** `Historical Market Data`, `Trading`, `Server Events`, `Configuration`

### Aturan khusus Trading

- Modelnya *account-scoped*: hampir semua path mengandung `{account_id}`. Snapshot, operasi asinkron, history berbasis cursor, dan stream WebSocket diatur di guide *Runtime Semantics* [11]; rumus equity, floating PnL, used margin, dan konversi mata uang ada di guide *Formulas & Calculations* [12]. API ini merujuk kedua guide itu sebagai bagian dari kontrak perilaku.
- Dua operasi WebSocket (`getWSEvents`, `getWSTicks`) dimodelkan di YAML sebagai `POST /v1/server-events/...`, tetapi halaman reference `llms.txt` menyebutnya “WebSocket `/v1/server-events/...`”. Perlakukan YAML sebagai kontrak HTTP subscription-nya dan halaman WS sebagai kontrak stream-nya; ini satu-satunya perbedaan penyebutan method antara YAML dan llms.txt yang ditemukan. [3][8]
- Write trading bersifat asinkron: buat operasi, lalu cocokkan ACK dengan hasil akhir melalui `getOperationStatus` dan/atau stream server events. [11]

### 3.1 Tabel semua operasi (16 operasi)

| # | Method | Path | `operationId` | Ringkasan | Halaman reference |
|---:|---|---|---|---|---|
| 1 | GET | `/v1/market-data/accounts/{account_id}/candles` | `getCandleHistory` | Get candle history | [ref](https://www.exness-api.com/reference/trading/get-candle-history) |
| 2 | POST | `/v1/trading/accounts/{account_id}/orders` | `placePendingOrder` | Place pending order | [ref](https://www.exness-api.com/reference/trading/place-pending-order) |
| 3 | PATCH | `/v1/trading/accounts/{account_id}/orders/{order_id}` | `modifyOrder` | Modify active order | [ref](https://www.exness-api.com/reference/trading/modify-order) |
| 4 | DELETE | `/v1/trading/accounts/{account_id}/orders/{order_id}` | `cancelPendingOrder` | Cancel pending or SLTP order | [ref](https://www.exness-api.com/reference/trading/cancel-pending-order) |
| 5 | POST | `/v1/trading/accounts/{account_id}/positions` | `openPosition` | Open position | [ref](https://www.exness-api.com/reference/trading/open-position) |
| 6 | DELETE | `/v1/trading/accounts/{account_id}/positions/{position_id}` | `closePosition` | Close position | [ref](https://www.exness-api.com/reference/trading/close-position) |
| 7 | GET | `/v1/trading/accounts/{account_id}/snapshot` | `getTradingStateSnapshot` | Get snapshot | [ref](https://www.exness-api.com/reference/trading/get-trading-state-snapshot) |
| 8 | GET | `/v1/trading/accounts/{account_id}/operations/{operation_id}` | `getOperationStatus` | Get operation status | [ref](https://www.exness-api.com/reference/trading/get-operation-status) |
| 9 | GET | `/v1/history/accounts/{account_id}/orders` | `getOrdersHistory` | Get orders history | [ref](https://www.exness-api.com/reference/trading/get-orders-history) |
| 10 | GET | `/v1/history/accounts/{account_id}/deals` | `getDealsHistory` | Get deals history | [ref](https://www.exness-api.com/reference/trading/get-deals-history) |
| 11 | POST | `/v1/server-events/accounts/{account_id}/ws/events` | `getWSEvents` | Server events subscription | [ref](https://www.exness-api.com/reference/trading/get-ws-events) |
| 12 | POST | `/v1/server-events/accounts/{account_id}/ws/ticks` | `getWSTicks` | Ticks subscription | [ref](https://www.exness-api.com/reference/trading/get-ws-ticks) |
| 13 | GET | `/v1/configuration/accounts/{account_id}/account` | `getAccountDetails` | Get account info | [ref](https://www.exness-api.com/reference/trading/get-account-details) |
| 14 | GET | `/v1/configuration/accounts/{account_id}/instruments` | `getAvailableInstrumentList` | Get available instrument list | [ref](https://www.exness-api.com/reference/trading/get-available-instrument-list) |
| 15 | GET | `/v1/configuration/accounts/{account_id}/instruments/{instrument}/conditions` | `getInstrumentCondition` | Get instrument condition | [ref](https://www.exness-api.com/reference/trading/get-instrument-condition) |
| 16 | GET | `/v1/configuration/accounts/{account_id}/limits` | `getLimits` | Get API limits | [ref](https://www.exness-api.com/reference/trading/get-limits) |

### 3.2 Detail tiap operasi

#### GET `/v1/market-data/accounts/{account_id}/candles` — Get candle history

`operationId`: `getCandleHistory` tags: `Historical Market Data` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns historical candles for the selected instrument and timeframe. Note: Candle history is available for: - ask - bid - both ask and bid Rules: - 'from' is required - use either: - from + count - or from + to - 'from' must be earlier than `to` - 'count' is bidirectional and its absolute value must not exceed the configured candle limit - if 'to' is used, the requested range must not exceed the configured candle limit - retrieve the current limit from `GET /v1/configuration/accounts/{account_id}/limits` - returned candles are sorted in ascending time order, from older to newer Time range semantics: - `from` is inclusive - `to` is exclusive - A candle is included if its open time is greater than or equal to `from` and strictly less than `to` - Example: for H1 candles, `from=12:00`, `to=13:00` returns the candle with open time `12:00`, not a separate `13:00` candle. Historical data availability depends on timeframe: - S1 → 1 day - S5 → 5 days - S15 → 15 days - M1, M3 → 1 year - M5, M10 → 2 years - M15, M30 → 3 years - H1+ → full available history Possible public error codes include: - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_PRICE_TYPE` - `MARKET_INSTRUMENT_NOT_FOUND` - `MARKET_NO_QUOTES`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `instrument` | query | ya | `InstrumentName` | Instrument symbolic identifier |
| `price_type` | query | tidak | string enum=[bid, ask, both] default='bid' | Candle price type. |
| `timeframe` | query | ya | string enum=[S1, S5, S15, M1, M3, M5, M10, M15, M30, H1, H2, H4, D1, W1, MN] | Candle timeframe |
| `from` | query | ya | string(date-time) | Start of requested time range |
| `to` | query | tidak | string(date-time) | Must not exceed the configured candle count from `GET /v1/configuration/accounts/{account_id}/limits`. |
| `count` | query | tidak | oneOf[integer; integer] | Cannot be used together with 'to'. Must be non-zero and within the configured absolute candle limit. |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-candle-history](https://www.exness-api.com/reference/trading/get-candle-history)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Candle history returned successfully | `CandleHistoryResponse` {candles: array} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### POST `/v1/trading/accounts/{account_id}/orders` — Place pending order

`operationId`: `placePendingOrder` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Creates a new pending order or sets SL/TP for a position with a new SLTP order. Order type may be: - limit - stop - sltp Market orders are not accepted by this method. To open a position with immediate execution, use `POST /v1/trading/accounts/{account_id}/positions`. Runtime restrictions: - unavailable if trade_mode is trading_disabled - unavailable if account_status is close_only, except for SLTP orders Instrument-specific request validation: - resolve validation inputs from `GET /v1/configuration/accounts/{account_id}/instruments/{instrument}/conditions` - `volume` must satisfy `volume_min`, `volume_max`, and `volume_step` - request price fields (`price`, `stop_loss_price`, `take_profit_price`) must use at most `point_digits` fractional digits - the implied minimum price increment is `10^-point_digits` The method returns ACK response. Final transaction result is delivered through Server Events. Consistency and recovery notes: - Closed positions and final-state orders are retained for 1 month (subject to clarification). - If `operation_id` is not received in the REST ACK response, or is not received in Server events subscription, or an unknown `operation_id` is received, the client should restart Server events subscription and reconcile state using snapshots of currently open positions and pending orders. Synchronous REST errors are returned before the ACK response and cover request shape, authentication, authorization, account lookup, rate limiting, and temporary service availability. Asynchronous final operation errors are delivered through `transaction_event` and operation status. Possible public final error codes include: - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` - `REQUEST_INVALID` - `REQUEST_INVALID_PRICE` - `MARKET_INSTRUMENT_NOT_FOUND` - `MARKET_TRADE_DISABLED` - `MARKET_CLOSE_ONLY` - `MARKET_SESSION_CLOSED` - `MARKET_NO_QUOTES` - `TRADING_RULE_VOLUME_TOO_SMALL` - `TRADING_RULE_VOLUME_TOO_LARGE` - `TRADING_RULE_INVALID_VOLUME_STEP` - `TRADING_RULE_INVALID_PRICE_LEVELS` - `TRADING_RULE_INSUFFICIENT_MARGIN` - `TRADING_RULE_MARGIN_LEVEL_TOO_LOW` - `TRADING_RULE_OPERATION_RESTRICTED` - `TRADING_RULE_TOO_MANY_PENDING_ORDERS` - `EXECUTION_REQUOTE` - `EXECUTION_REJECTED` - `SYSTEM_RATE_LIMIT` - `SYSTEM_TEMPORARY_UNAVAILABLE`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Request body:** Body (wajib) — application/json: `NewPendingOrderRequest`

**Halaman reference:** [https://www.exness-api.com/reference/trading/place-pending-order](https://www.exness-api.com/reference/trading/place-pending-order)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 202 | ACK | `AckResponse` {operation_id:  allOf[`UInt64String`], client_request_id: string, status: string enum=[accepted]} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### PATCH `/v1/trading/accounts/{account_id}/orders/{order_id}` — Modify active order

`operationId`: `modifyOrder` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Modifies active pending or SLTP order parameters. Runtime restrictions: - unavailable if trade_mode is trading_disabled - unavailable if account_status is close_only Supported changes: - price - stop_loss_price - take_profit_price For `stop_loss_price` and `take_profit_price`: - omitted field is not changed - string value sets a new SL/TP price - `null` removes the corresponding SL/TP value The method returns ACK response. Final transaction result is delivered through Server Events. Consistency and recovery notes: - Closed positions and final-state orders are retained for 1 month (subject to clarification). - If `operation_id` is not received in the REST ACK response, or is not received in Server events subscription, or an unknown `operation_id` is received, the client should restart Server events subscription and reconcile state using snapshots of currently open positions and pending orders.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `order_id` | path | ya | `UInt64String` | Order identifier |

**Request body:** Body (wajib) — application/json: `ModifyOrderRequest` {price: `InstrumentPriceString`, stop_loss_price:  allOf[`InstrumentPriceString`], take_profit_price:  allOf[`InstrumentPriceString`], comment: string}

**Halaman reference:** [https://www.exness-api.com/reference/trading/modify-order](https://www.exness-api.com/reference/trading/modify-order)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 202 | ACK | `AckResponse` {operation_id:  allOf[`UInt64String`], client_request_id: string, status: string enum=[accepted]} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### DELETE `/v1/trading/accounts/{account_id}/orders/{order_id}` — Cancel pending or SLTP order

`operationId`: `cancelPendingOrder` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Cancels the selected pending or SLTP order. Runtime restrictions: - unavailable if trade_mode is trading_disabled Rules: - pending and SLTP orders can be cancelled - filled, cancelled, or rejected orders cannot be cancelled - if the order is not found or is no longer cancellable, the request is rejected The method returns ACK response. Final transaction result is delivered through Server Events. Consistency and recovery notes: - Closed positions and final-state orders are retained for 1 month (subject to clarification). - If `operation_id` is not received in the REST ACK response, or is not received in Server events subscription, or an unknown `operation_id` is received the client should restart Server events subscription and reconcile state using snapshots of currently open positions and pending orders.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `order_id` | path | ya | `UInt64String` | Order identifier |

**Halaman reference:** [https://www.exness-api.com/reference/trading/cancel-pending-order](https://www.exness-api.com/reference/trading/cancel-pending-order)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 202 | ACK | `AckResponse` {operation_id:  allOf[`UInt64String`], client_request_id: string, status: string enum=[accepted]} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### POST `/v1/trading/accounts/{account_id}/positions` — Open position

`operationId`: `openPosition` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Opens a new position using immediate market execution. This method represents the client intent to open exposure. The resulting transaction may include an order, deal, position and account_state. On position open, account_state may change because used margin is recalculated; if opening commission is charged, balance changes as well. Runtime restrictions: - unavailable if trade_mode is trading_disabled - unavailable if account_status is close_only Instrument-specific request validation: - resolve validation inputs from `GET /v1/configuration/accounts/{account_id}/instruments/{instrument}/conditions` - `volume` must satisfy `volume_min`, `volume_max`, and `volume_step` - request price fields (`price`, `stop_loss_price`, `take_profit_price`) must use at most `point_digits` fractional digits - the implied minimum price increment is `10^-point_digits` The method returns ACK response. Final transaction result is delivered through Server Events. Consistency and recovery notes: - Closed positions and final-state orders are retained for 1 month (subject to clarification). - If `operation_id` is not received in the REST ACK response, or is not received in Server events subscription, or an unknown `operation_id` is received, the client should restart Server events subscription and reconcile state using snapshots of currently open positions and pending orders. Synchronous REST errors are returned before the ACK response and cover request shape, authentication, authorization, account lookup, rate limiting, and temporary service availability. Asynchronous final operation errors are delivered through `transaction_event` and operation status. Possible public final error codes include: - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` - `REQUEST_INVALID` - `REQUEST_INVALID_PRICE` - `MARKET_INSTRUMENT_NOT_FOUND` - `MARKET_TRADE_DISABLED` - `MARKET_CLOSE_ONLY` - `MARKET_SESSION_CLOSED` - `MARKET_NO_QUOTES` - `TRADING_RULE_VOLUME_TOO_SMALL` - `TRADING_RULE_VOLUME_TOO_LARGE` - `TRADING_RULE_INVALID_VOLUME_STEP` - `TRADING_RULE_INVALID_PRICE_LEVELS` - `TRADING_RULE_INSUFFICIENT_MARGIN` - `TRADING_RULE_MARGIN_LEVEL_TOO_LOW` - `TRADING_RULE_OPERATION_RESTRICTED` - `TRADING_RULE_TOO_MANY_OPEN_POSITIONS` - `EXECUTION_REQUOTE` - `EXECUTION_REJECTED` - `SYSTEM_RATE_LIMIT` - `SYSTEM_TEMPORARY_UNAVAILABLE`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Request body:** Body (wajib) — application/json: `OpenPositionRequest` {instrument: `InstrumentName`, side: string enum=[buy, sell], volume: `InstrumentVolumeString`, price: `InstrumentPriceString`, deviation:  allOf[`DeviationString`], stop_loss_price: `InstrumentPriceString`, take_profit_price: `InstrumentPriceString`, comment: string}

**Halaman reference:** [https://www.exness-api.com/reference/trading/open-position](https://www.exness-api.com/reference/trading/open-position)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 202 | ACK | `AckResponse` {operation_id:  allOf[`UInt64String`], client_request_id: string, status: string enum=[accepted]} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### DELETE `/v1/trading/accounts/{account_id}/positions/{position_id}` — Close position

`operationId`: `closePosition` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Closes the selected open position. Runtime restrictions: - unavailable if trade_mode is trading_disabled The method supports both: - full close - partial close Rules: - if volume is omitted, the whole remaining position volume is closed - if volume is provided, partial close is performed - volume must be greater than 0, except close-by requests where `volume=0` is accepted and treated the same as an omitted volume - volume must not exceed current open position volume The method returns ACK response. Final transaction result is delivered through Server Events. Supported filters: - volume: for partial close - price - deviation: optional maximum allowed price deviation for position close execution, expressed in points - close_by_position_id Consistency and recovery notes: - Closed positions and final-state orders are retained for 1 month (subject to clarification). - If `operation_id` is not received in the REST ACK response, or is not received in Server events subscription, or an unknown `operation_id` is received, the client should restart Server events subscription and reconcile state using snapshots of currently open positions and pending orders.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `position_id` | path | ya | `UInt64String` | Position identifier |
| `volume` | query | tidak | `ClosePositionVolumeString` | Optional close volume. If omitted, full close is performed. If provided, partial close is performed. For close-by requests with `close_by_position_id`, zero values such as `0`, `0.0`, and `0.00` are accepted and treated the same as an omitted volume. |
| `price` | query | tidak | `InstrumentPriceString` | Optional requested close price. Applicable for execution modes where price is required or supported. |
| `deviation` | query | tidak | allOf[`DeviationString`] | Optional maximum allowed price deviation for position close execution, expressed in points. The field is applicable only when a requested execution price is provided. For instant execution: - if the execution price differs from the requested price within the specified deviation, the order may be executed at the new price without requote - if the difference exceeds the specified deviation, the request may be rejected with requote For market execution: - execution is performed at the available market price - deviation will be ignored If `deviation` is omitted, no explicit deviation tolerance is provided by the client. In this case, instant execution requires execution at the requested price or may result in requote. |
| `close_by_position_id` | query | tidak | `UInt64String` | Opposite position identifier for close-by operation. Applicable only for account models and instruments where close-by is supported. |

**Halaman reference:** [https://www.exness-api.com/reference/trading/close-position](https://www.exness-api.com/reference/trading/close-position)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 202 | ACK | `AckResponse` {operation_id:  allOf[`UInt64String`], client_request_id: string, status: string enum=[accepted]} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/trading/accounts/{account_id}/snapshot` — Get snapshot

`operationId`: `getTradingStateSnapshot` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns the current trading state snapshot for the selected account. The payload matches the `trading_state_snapshot` event delivered through the trading events stream. The snapshot contains current open orders, open positions, and account_state. Runtime restrictions: - unavailable if trade_mode is trading_disabled

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-trading-state-snapshot](https://www.exness-api.com/reference/trading/get-trading-state-snapshot)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Trading state snapshot. | `TradingStateSnapshot` {orders: array of `Order` {order_id:  allOf[`UInt64String`], position_id:  allOf[`UInt64String`], order_type: string enum=[market, stop, limit, sltp], state: string enum=[pending_new, placed, filled, cancelled, rejected], direction: string enum=[buy, sell], instrument: `InstrumentName`, price:  allOf[`DecimalString`], stop_loss_price:  allOf[`DecimalString`], take_profit_price:  allOf[`DecimalString`], create_time: string(date-time), update_time: string(date-time), volume:  allOf[`DecimalString`], reason: `OrderReason` enum=[undefined, sl, tp, so, margin_check_failed, dealer, close_by, stock_split, trading_server]}, positions: array of `Position` {position_id:  allOf[`UInt64String`], direction: string enum=[buy, sell], instrument: `InstrumentName`, initial_volume: `DecimalString`, volume: `DecimalString`, open_price:  allOf[`DecimalString`], state: string enum=[open, closed], margin_rate:  allOf[`DecimalString`], create_time: string(date-time), commission:  allOf[`DecimalString`], swap:  allOf[`DecimalString`], rollover_time: string(date-time)}, account_state: `AccountState` {balance: `DecimalString`, equity: `DecimalString`, used_margin: `DecimalString`}} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/trading/accounts/{account_id}/operations/{operation_id}` — Get operation status

`operationId`: `getOperationStatus` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns the current status of an asynchronous trading operation. Use this endpoint to poll for the result of a trading operation when the corresponding `transaction_event` is not received through the Trading events subscription within an expected time window. Rules: - the operation must belong to the specified account - pending operations may transition to a terminal state at any time - operations are retained for 24 hours Operation status values: - `pending`: the operation has been accepted and is being processed - `confirmed`: the operation completed successfully; state changes are reflected in the account - `rejected`: the operation was rejected by trading rules or risk checks - `failed`: the operation could not be processed due to an internal error

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `operation_id` | path | ya | `UInt64String` | Operation identifier returned in the ACK response |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-operation-status](https://www.exness-api.com/reference/trading/get-operation-status)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Operation status | `OperationStatusResponse` {operation_id:  allOf[`UInt64String`], status: string enum=[pending, confirmed, rejected, failed], request_type: `TradingRequestType` enum=[open_position, close_position, create_order, modify_order, cancel_order], client_request_id: string, error_code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string, created_at: string(date-time), updated_at: string(date-time)} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Operation or account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/history/accounts/{account_id}/orders` — Get orders history

`operationId`: `getOrdersHistory` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns historical closed orders within the configured history age and range limits. Orders: - available order states: filled, cancelled, rejected - open, placed, or pending orders are not returned by this method and should be retrieved through the trading state snapshot - positions of filled orders are not returned by this method and can be calculated based on deals with type = 'open', 'close' Query rules: - `from` is required when `cursor` is not provided - `from` must be earlier than the current server time - the requested history window must be within the configured history age - the requested range length must not exceed the configured history range - retrieve the current values from `GET /v1/configuration/accounts/{account_id}/limits` - use either: - 'from' + optional 'to' - or 'cursor' - 'to' must be later than 'from' - 'cursor' cannot be combined with filters other than `limit` - `limit` must be between 1 and 200 - returned orders are sorted in ascending order by `event_time`, from older to newer Filtering: - by order state: filled, cancelled, rejected - by instrument Response composition: - each item contains exactly one historical order - orders are returned only if their own `event_time` is within the requested range - related objects outside the requested range are not expanded into the response Runtime restrictions: - unavailable if trade_mode is trading_disabled

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `from` | query | tidak | string(date-time) | Inclusive range start in UTC. Required when `cursor` is not provided. Must be earlier than the current server time. |
| `to` | query | tidak | string(date-time) | Exclusive range end in UTC. Must be later than `from`. The requested window must be within the configured history age. The requested range must not exceed the configured history range. |
| `cursor` | query | tidak | string | Opaque continuation token returned by the previous response page. |
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. Default is 100. Must be between 1 and 200. |
| `order_state` | query | tidak | string enum=[filled, cancelled, rejected] | Closed order state filter. Applicable only to order history records. |
| `instrument` | query | tidak | `InstrumentName` | Instrument symbolic identifier filter |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-orders-history](https://www.exness-api.com/reference/trading/get-orders-history)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Orders history returned successfully | `OrdersHistoryResponse` {items: array of `OrderHistoryItem` {event_time: string(date-time), order: `Order` {order_id:  allOf[`UInt64String`], position_id:  allOf[`UInt64String`], order_type: string enum=[market, stop, limit, sltp], state: string enum=[pending_new, placed, filled, cancelled, rejected], direction: string enum=[buy, sell], instrument: `InstrumentName`, price:  allOf[`DecimalString`], stop_loss_price:  allOf[`DecimalString`], take_profit_price:  allOf[`DecimalString`], create_time: string(date-time), update_time: string(date-time), volume:  allOf[`DecimalString`], reason: `OrderReason` enum=[undefined, sl, tp, so, margin_check_failed, dealer, close_by, stock_split, trading_server]}}, next_cursor: string, has_more: boolean, range: object {from: string(date-time), to: string(date-time)}} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/history/accounts/{account_id}/deals` — Get deals history

`operationId`: `getDealsHistory` tags: `Trading` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns historical deals within the configured history age and range limits. Time filters use UTC RFC 3339. `EXN-TIMESTAMP` uses Unix milliseconds. Example encoded path (adjust dates to the account's history limits): `/v1/history/accounts/123456/deals?from=2026-11-16T10%3A30%3A00Z&to=2026-11-16T11%3A30%3A00Z`. The signed `path` in `EXN-DATA` must match the encoded path and query sent. Deals: - all deal types may be returned - deals do not have lifecycle statuses - deals may represent both trading activity and balance operations - deal-to-order relation is exposed through `deal.order_id`, when applicable Supported deal types: - open: position opening deal - close: position closing deal - balance: deposit or withdrawal - null_compensation - admin_fee - swap_fee - dividend - exness_dollar Query rules: - `from` is required when `cursor` is not provided - `from` must be earlier than the current server time - the requested history window must be within the configured history age - the requested range length must not exceed the configured history range - retrieve the current values from `GET /v1/configuration/accounts/{account_id}/limits` - use either: - 'from' + optional 'to' - or 'cursor' - 'to' must be later than 'from' - 'cursor' cannot be combined with filters other than `limit` - `limit` must be between 1 and 200 - returned deals are sorted in ascending order by `event_time`, from older to newer Filtering: - by deal type: open, close, balance, null_compensation, admin_fee, swap_fee, dividend, exness_dollar - by instrument Response composition: - each item contains exactly one historical deal - deals are returned only if their own `event_time` is within the requested range - related objects outside the requested range are not expanded into the response Runtime restrictions: - unavailable if trade_mode is trading_disabled

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `from` | query | tidak | string(date-time) | Inclusive UTC range start in RFC 3339 format. Required without `cursor`; must be earlier than server time and within `history_age_days`. |
| `to` | query | tidak | string(date-time) | Exclusive UTC range end in RFC 3339 format. Must be later than `from`. The window must fit `history_age_days` and `history_range_days`. |
| `cursor` | query | tidak | string | Opaque continuation token returned by the previous response page. |
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. Default is 100. Must be between 1 and 200. |
| `deal_type` | query | tidak | string enum=[open, close, balance, null_compensation, admin_fee, swap_fee, dividend, exness_dollar] | Deal type filter |
| `instrument` | query | tidak | `InstrumentName` | Instrument symbolic identifier filter |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-deals-history](https://www.exness-api.com/reference/trading/get-deals-history)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Deals history returned successfully | `DealsHistoryResponse` {items: array of `DealHistoryItem` {event_time: string(date-time), deal: `Deal` {deal_id:  allOf[`UInt64String`], order_id:  allOf[`UInt64String`], position_id:  allOf[`UInt64String`], type: string enum=[open, close, balance, null_compensation, swap_fee, admin_fee, dividend, exness_dollar], direction: string enum=[buy, sell], instrument: `InstrumentName`, volume:  allOf[`DecimalString`], price:  allOf[`DecimalString`], profit: `ProfitAmount` {amount: `DecimalString`, currency: string}, create_time: string(date-time), commission:  allOf[`DecimalString`]}}, next_cursor: string, has_more: boolean, range: object {from: string(date-time), to: string(date-time)}} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### POST `/v1/server-events/accounts/{account_id}/ws/events` — Server events subscription

`operationId`: `getWSEvents` tags: `Server Events` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

This OpenAPI operation models the WebSocket subscription command message. Clients SHOULD include `User-Agent` in the HTTP `GET` handshake to identify their application or integration. For API-key authentication, send all six signing headers. The signed `path` in `EXN-DATA` must match the exact request path `/v1/server-events/accounts/{account_id}/ws/events`, including any query string. Use this stream for: - transactions - account_state - instruments - hmr Do not subscribe to `ticks` through this stream. Use `/v1/server-events/accounts/{account_id}/ws/ticks` for live ticks. Server events subscription provides realtime updates about: - finalized account and trading state changes - rejected or failed processing results - account state events - HMR period snapshots and updates - instrument updates After successful subscription to `transactions`, the server sends `trading_state_snapshot` containing the current trading state of the account. Subsequent finalized account and trading state changes are delivered through `transaction_event`. A transaction event may represent: - a trading transaction - a non-trading balance transaction - a rejected or failed processing result without changed trading entities Trading transactions contain only entities that were created or changed as a result of the concrete transaction. Examples: - pending order placement may include one order and account_state - pending order placement with SL/TP may include multiple changed orders, for example the main pending order and a related SLTP order, plus account_state - market order execution may include order, deal, position and account_state - partial position close is delivered as a transaction_event; the position remains open and its volume decreases - position close may include order, deal, position and account_state Trading snapshot may represent active SL/TP values directly on the related pending order, while transaction_event may include a separate SLTP order as one of the changed entities. Non-trading balance transactions are also delivered as transaction events. For a balance-type deal (`type: balance`), `profit.amount` is signed: credit transactions such as deposits are positive, and debit transactions such as withdrawals are negative. The sign indicates whether the transaction credits or debits the account balance. Examples: - balance (deposit, withdrawal) - null_compensation - swap_fee - admin_fee - dividend - exness_dollar Such events may contain only a balance-type deal and account_state. `operation_id` is omitted when absent, including for non-trading balance transactions. Rejected or failed processing results are also delivered through `transaction_event`. They may contain an empty payload when no trading entities were changed. `status` values have the following meaning: - `success` means a finalized account or trading state change was produced - `rejected` means processing was rejected by validation or trading rules - `failed` means processing failed Subscription `account_state` delivers periodic account floating state updates. In the current version, this subscription is intended for equity monitoring and sends `account_state_event` messages with: - balance - equity - used_margin These events represent account state recalculation, primarily equity / floating state changes. Balance-changing operations are not delivered through `account_state`. The current standard delivery interval is 2 seconds. Correlation fields: - `operation_id` identifies the concrete operation or platform-generated event operation and is placed at the event envelope level Standalone periodic account state events are delivered through `account_state_event`. Subscription `hmr` delivers High Margin Requirement events through this same server events stream. The client must supply an explicit list of `instruments` to receive HMR period events for. HMR events are delivered without the generic `payload` wrapper. For `hmr_snapshot`, `periods` is placed at the event top level. For `hmr_update`, `upserted_periods` and `removed_period_ids` are placed at the event top level. HMR events do not include `event_time` in the current version. After a successful `hmr` subscription, the server sends an `hmr_snapshot` message containing the full active and scheduled future HMR period state applicable to the selected account in `periods`. This snapshot is a recalculation of the client-applicable HMR conditions at the time it is produced; it is not a list of changed fields. Each period reports the concrete `instruments` it affects. Subscription rules: - the client must provide one or more instruments; there is no `all` wildcard for `hmr` - each requested instrument must be available for the selected account - the list of instruments available for subscription can be retrieved using `GET /v1/configuration/accounts/{account_id}/instruments` - if at least one requested instrument is not available for the account, the entire `hmr` subscription request is rejected; existing subscriptions are not affected The server may send a new `hmr_snapshot` during an active subscription only when the account's effective flexible HMR status changes. Clients should replace their local HMR period state with the latest snapshot. New or updated HMR periods and removed HMR periods are delivered as incremental `hmr_update` messages while the `hmr` subscription is active. Clients should apply incremental updates on top of the latest HMR period snapshot and treat any subsequent `hmr_snapshot` as the new full baseline. To stop receiving HMR period updates, send an `unsubscribe` request with `event: hmr` and the instrument list to remove from the active subscription. Subscription `instruments` delivers realtime instrument condition updates. After successful subscription, the client receives `instrument_event` messages only for instruments included in the subscription request. Subscription rules: - the client may subscribe to one or more instruments; use `["all"]` to subscribe to all instruments available for the selected account - each requested instrument must be available for the selected account - the list of instruments available for subscription can be retrieved using `GET /v1/configuration/accounts/{account_id}/instruments` - if at least one requested instrument is not available for the account, the entire subscription request is rejected; existing subscriptions are not affected Instrument update semantics: - an `instrument_event` is sent when an instrument is created, updated, or deleted in the configuration; `action` indicates the lifecycle stage: `new`, `upd`, or `del` - the event contains the full current instrument condition object, not only changed fields; the payload schema matches `InstrumentConditionResponse` - events are account-scoped: the payload is resolved for the selected account and may differ between accounts - events are delivered only for instruments selected in the subscription request To stop receiving instrument updates, send an `unsubscribe` request with `event: instruments` and the instrument list to remove from the active subscription. Use `["all"]` to unsubscribe from all instrument updates. Runtime restrictions: - unavailable if trade_mode is trading_disabled Recovery guarantees and limits: - The WebSocket connection is not a durable event log. The server does not support replaying missed events, resuming a previous connection, or requesting gap-fill by `id`, `operation_id`, or timestamp. - Events are delivered only while the connection is alive and the corresponding subscription is active. Events produced while the client is disconnected or not subscribed may be missed. - If the per-connection send buffer overflows, for example because the client reads too slowly, the server may close the WebSocket connection; missed messages from that connection are not replayed. - On reconnect, the client must open a new WebSocket connection, send subscribe requests again, and treat the new `trading_state_snapshot` as the baseline for current state. - The snapshot contains current open orders, open positions, and account state. It does not reconstruct every missed `transaction_event`; use Trading History to reconcile historical orders and deals when needed. - If a REST ACK was received but the expected `operation_id` is not observed in Server Events, poll `GET /v1/trading/accounts/{account_id}/operations/{operation_id}` while operation status is retained, then reconcile current state using the trading snapshot. - If the client receives an unknown `operation_id` or cannot prove event continuity after reconnect, it should resubscribe and reconcile from snapshots instead of assuming that no events were missed.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Request body:** Body (wajib) — application/json: `WSEventsCommandRequestData`

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-ws-events](https://www.exness-api.com/reference/trading/get-ws-events)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK | `WSTradingEvent` |
| 400 | Bad Request | `WsErrorResponse` {id: string, code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### POST `/v1/server-events/accounts/{account_id}/ws/ticks` — Ticks subscription

`operationId`: `getWSTicks` tags: `Server Events` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

This OpenAPI operation models the WebSocket subscription command message. Clients SHOULD include `User-Agent` in the HTTP `GET` handshake to identify their application or integration. For API-key authentication, send all six signing headers. The signed `path` in `EXN-DATA` must match the exact request path `/v1/server-events/accounts/{account_id}/ws/ticks`, including any query string. Use this stream for live ticks and optional replay of the latest available tick. Do not subscribe to `transactions`, `account_state`, `instruments`, or `hmr` through this stream. Ticks subscription provides realtime Bid/Ask prices for subscribed instruments. In order to ensure system stability and performance, tick updates may be throttled. The delivery frequency may be reduced up to one update per 500ms. Set `subscribe.send-last-ticks-on-subscribe` to `true` to request the latest available tick for each newly subscribed instrument. The option defaults to `false`. Cache misses are resolved in the background. Initial quotes follow the account's tick delivery policy. In a coalescing window, live ticks take precedence. During a quiet window, only the requesting connection receives the fallback. AP skips the fallback if an equally recent or newer tick has already been queued for the subscription. Runtime restrictions: - unavailable if trade_mode is trading_disabled

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Request body:** Body (wajib) — application/json: `WSTicksSubscribeRequestData` {id: string, subscribe: object {event: string enum=[ticks], instruments: array of `InstrumentName`, send-last-ticks-on-subscribe: boolean default=False}}

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-ws-ticks](https://www.exness-api.com/reference/trading/get-ws-ticks)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK | `WSTick` {instrument: `InstrumentName`, bid: number(double), ask: number(double), timestamp: string(date-time)} |
| 400 | Bad Request Possible reasons: - bad request - trading disabled | `WsErrorResponse` {id: string, code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/configuration/accounts/{account_id}/account` — Get account info

`operationId`: `getAccountDetails` tags: `Configuration` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns account information and settings. `stream_id` identifies the account's price stream. It is distinct from the commercial account type and must be treated as an opaque identifier. `trade_mode` and `account_status` are independent fields. Any combination of these fields is valid. Examples: - `trade_mode=trading_disabled` with `account_status=active` - `trade_mode=enabled` with `account_status=close_only`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-account-details](https://www.exness-api.com/reference/trading/get-account-details)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK | `AccountDetailsResponse` {account_id:  allOf[`UInt64String`], stream_id: string, account_type: string, account_name: string, create_date: string(date-time), is_demo: boolean, settings: `AccountSettings` {currency: string, leverage: string, margin_call_level: `DecimalString`, stopout_level: `DecimalString`, trade_mode: `TradeMode` enum=[enabled, trading_disabled], account_status: `AccountTradingStatus` enum=[active, close_only], execution_mode: `ExecutionMode` enum=[undefined, instant, market]}} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/configuration/accounts/{account_id}/instruments` — Get available instrument list

`operationId`: `getAvailableInstrumentList` tags: `Configuration` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns only names of instruments available for the selected account. By default, the list includes configured instruments whose trading is disabled, including instruments restricted by Exness API policy. Indices are available for market data and trading through the Public Trading API, subject to instrument and account trading conditions and market sessions. The Stocks category remains restricted for market data and trading operations. These category restrictions do not hide existing orders, positions, or trading history, or prevent their transaction-event updates. Set `tradable_only=true` to return only unrestricted instruments enabled by the instrument and account trading conditions. Close-only instruments are included. This filter does not evaluate trading sessions: an included instrument can still report `trade_mode: trading_disabled` from the conditions endpoint during market closures.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `tradable_only` | query | tidak | boolean default=False | Return only instruments eligible under static trading configuration and Exness API policy. The Stocks category is excluded by Public API policy; Indices are not category-restricted. Omitted or false returns the complete list. Accepts only lowercase `true` or `false`. |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-available-instrument-list](https://www.exness-api.com/reference/trading/get-available-instrument-list)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK | `InstrumentNameListResponse` {instruments: array of `InstrumentName`} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/configuration/accounts/{account_id}/instruments/{instrument}/conditions` — Get instrument condition

`operationId`: `getInstrumentCondition` tags: `Configuration` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns trading conditions, trading sessions and commission settings for one selected instrument. This response is the source of per-instrument trading validation inputs used by mutating trading methods: - `volume_min`, `volume_max`, `volume_step` for volume validation - `point_digits` for price precision and implied price step `10^-point_digits`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |
| `instrument` | path | ya | `InstrumentName` | Instrument symbolic identifier |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-instrument-condition](https://www.exness-api.com/reference/trading/get-instrument-condition)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK | `InstrumentConditionResponse` {instrument:  allOf[`InstrumentName`], description: string, international_name: string, category: string, base_currency: string, quote_currency: string, margin_currency: string, point_digits: integer(int32), calc_mode: `CalculationMode` enum=[undefined, forex, forex_no_leverage, cfd, cfd_leverage], exec_mode: `ExecutionMode` enum=[undefined, instant, market], margin_percent:  allOf[`DecimalString`], contract_size:  allOf[`DecimalString`], volume_min:  allOf[`DecimalString`], volume_max:  allOf[`DecimalString`], volume_step:  allOf[`DecimalString`], swap_long:  allOf[`DecimalString`], swap_short:  allOf[`DecimalString`], swap_multipliers: array of `SwapMultiplier` {day: string, multiplier: integer(int32)}, trade_mode: `TradeMode` enum=[enabled, trading_disabled], order_types: array of `InstrumentOrderType` enum=[stop, limit, stoplimit, market], filling_modes: array of `FillingMode` enum=[fok, ioc, boc], trade_sessions: array of `InstrumentSession` {trade_mode: `TradeMode` enum=[enabled, trading_disabled], week_start_time: string, week_end_time: string}, commission_settings: `CommissionSettings` {commission_type: `CommissionType` enum=[undefined, per_lot_per_side, per_lot_per_trade, per_million_usd], commission_value: `Money` {amount: `DecimalString`, currency: string}}} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

#### GET `/v1/configuration/accounts/{account_id}/limits` — Get API limits

`operationId`: `getLimits` tags: `Configuration` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns the effective REST and WebSocket limits for the account. REST limits are reported for the whole AP cluster; WebSocket limits are enforced per server node.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `User-Agent` | header | tidak | string | Clients SHOULD include a User-Agent header identifying the application, integration, or library making the request. This information helps Exness analyze API usage and troubleshoot integration issues. |
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Halaman reference:** [https://www.exness-api.com/reference/trading/get-limits](https://www.exness-api.com/reference/trading/get-limits)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK | `LimitsResponse` {limits: `ApiLimits` {rest: `RestLimits` {global_account_rate: `GlobalRestRateLimit` {limit: integer, window_seconds: integer}, methods: array of `RestMethodLimits` {api_operation_id: string, http_method: `HttpMethod` enum=[GET, POST, PUT, PATCH, DELETE], path: string, rate_limit: `ApiRateLimit` {limit: integer, window_seconds: integer}, limits: `OperationRequestLimits` {max_candles_per_request: integer, max_candles_per_request_description: string, history_range_days: integer, history_age_days: integer}}}, websocket: `WebSocketLimits` {global_account_limits: `WebSocketGlobalAccountLimits` {max_active_connections: integer, max_inbound_message_bytes: integer, connection_rate: `WebSocketTokenBucketLimit` {limit: integer, window_seconds: number(double), burst: integer}, inbound_message_rate: `WebSocketTokenBucketLimit` {limit: integer, window_seconds: number(double), burst: integer}, strikes: `WebSocketStrikeLimits` {refill_amount: integer, threshold: integer, period_ms: integer}}, endpoints: array of `WebSocketEndpointLimits` {api_operation_id: string, http_method: `HttpMethod` enum=[GET, POST, PUT, PATCH, DELETE], path: string, connection_rate: `WebSocketTokenBucketLimit` {limit: integer, window_seconds: number(double), burst: integer}, inbound_message_rate: `WebSocketTokenBucketLimit` {limit: integer, window_seconds: number(double), burst: integer}, subscription_operation_rate: object}}}} |
| 400 | Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 401 | Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 403 | Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 404 | Account not found | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 503 | Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES` | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |
| 500 | Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string} |

## 4. Host Discovery — Exness Host Discovery API v1.0.0

File kontrak: [host-discovery.public.yaml](https://www.exness-api.com/openapi/host-discovery.public.yaml)

**Servers:** `/`

**Tags:** `Host Discovery`

### Aturan khusus Host Discovery

- Satu operasi saja: menyelesaikan Access Point sebuah akun trading. Query wajib `account_id`. Request dikirim ke host dari widget DNS Key Management, **bukan** ke Access Point; Access Point yang kembali dipakai untuk request Trader API dan koneksi WebSocket akun tersebut. Hasilnya disarankan di-cache per akun. [7][10]

### 4.1 Tabel semua operasi (1 operasi)

| # | Method | Path | `operationId` | Ringkasan | Halaman reference |
|---:|---|---|---|---|---|
| 1 | GET | `/v1/trading/access-point` | `getTradingAccessPoint` | Get Access Point | [ref](https://www.exness-api.com/reference/host-discovery/get-trading-access-point) |

### 4.2 Detail tiap operasi

#### GET `/v1/trading/access-point` — Get Access Point

`operationId`: `getTradingAccessPoint` tags: `Host Discovery` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns the Access Point URL of a trading account. Use it for the Trader API requests and WebSocket connections of this account. :::info Use the host from the DNS widget Send this request to the **host shown in the DNS widget** in Key Management, **not** to the account Access Point. ::: Requires the **Trading Full Access** or **Trading Read-only** scope. `account_id` must be a trading account that the API key is allowed to access. Sign the request as `GET`: include the complete path and query in the signed `path`, exactly as sent. `EXN-IDEMPOTENCY-KEY` is required and its value must be empty. The request is rate limited. Resolve the Access Point once and cache it in your application instead of calling this operation before every request. Errors use the codes from [Trading Error Codes](/trading/guides/troubleshooting#trading-error-codes).

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `account_id` | query | ya | `UInt64String` | Trading account number (associated with API key) |

**Halaman reference:** [https://www.exness-api.com/reference/host-discovery/get-trading-access-point](https://www.exness-api.com/reference/host-discovery/get-trading-access-point)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | The Access Point is resolved. | `AccessPointResponse` {access_point: string(uri), account_id: `UInt64String`} |
| 400 | Bad Request. `REQUEST_INVALID_PARAMETERS` is returned when a signing header is missing, the signed data does not match the request, or `account_id` is missing, repeated or malformed. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001, 3015], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS, REQUEST_RATE_LIMIT], description: string} |
| 401 | Authentication failed. Possible errors include: - `AUTH_INVALID_API_KEY`: the API key does not exist, is revoked or expired, the account is not available to the API key, the request comes from an IP address that the API key does not allow, or the request has no authentication headers - `AUTH_INVALID_SIGNATURE`: the signature is invalid, the timestamp is outside the allowed window, or the signed path differs from the transmitted path | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001, 3015], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS, REQUEST_RATE_LIMIT], description: string} |
| 403 | The API key is not allowed to perform this operation. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001, 3015], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS, REQUEST_RATE_LIMIT], description: string} |
| 429 | Endpoint rate limit exceeded. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001, 3015], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS, REQUEST_RATE_LIMIT], description: string} |
| 500 | Internal Server Error. The `description` ends with the hint to retry later or contact Support. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001, 3015], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS, REQUEST_RATE_LIMIT], description: string} |
| 503 | Service temporarily unavailable. This error can be returned before the API key is checked. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001, 3015], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS, REQUEST_RATE_LIMIT], description: string} |

## 5. Accounts (Account API) — Exness Account API v1.0.0

File kontrak: [account.public.yaml](https://www.exness-api.com/openapi/account.public.yaml)

**Servers:** `/`

**Tags:** `Account Settings`, `Trial Deposits`

### Aturan khusus Accounts

- Tiga operasi: ubah leverage yang diinginkan, ubah execution type, dan deposit ke akun trial ([1] overview).
- Pada HTTP 400 dari update setting: `code` numerik datang bersama `error_message`; `code` string boleh datang bersama `message` penjelas penolakan. [6]

### 5.1 Tabel semua operasi (3 operasi)

| # | Method | Path | `operationId` | Ringkasan | Halaman reference |
|---:|---|---|---|---|---|
| 1 | PATCH | `/v1/accounts/{account_id}/leverage_desired` | `patchAccountLeverageDesired` | Set desired leverage | [ref](https://www.exness-api.com/reference/account/patch-account-leverage-desired) |
| 2 | PATCH | `/v1/accounts/{account_id}/execution_type` | `patchAccountExecutionType` | Set execution type | [ref](https://www.exness-api.com/reference/account/patch-account-execution-type) |
| 3 | POST | `/v1/accounts/{account_id}/deposit` | `depositTrialAccount` | Deposit to a trial account | [ref](https://www.exness-api.com/reference/account/deposit-trial-account) |

### 5.2 Detail tiap operasi

#### PATCH `/v1/accounts/{account_id}/leverage_desired` — Set desired leverage

`operationId`: `patchAccountLeverageDesired` tags: `Account Settings` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Sets the desired leverage of a trading account. :::info Use the host from the DNS widget Send this request to the **host shown in the DNS widget** in Key Management, **not** to the account Access Point. ::: Requires the **Trading Full Access** scope. `account_id` must be a trading account that the API key is allowed to access. A `200` response means the setting is applied. The platform does not retry failed requests. For a `4xx` error, fix the cause first. After a timeout, a `5xx` or a `503` response, you can repeat the same request: it is safe. The last accepted request wins: do not repeat an outdated value after you have sent a newer one. `EXN-IDEMPOTENCY-KEY` is required for signing. The operation is synchronous, does not deduplicate requests by this key and does not return `operation_id`. For rejected updates, see [Accounts Troubleshooting](/accounts/guides/troubleshooting). The account must not have a migration in progress. Allowed values: a whole number from `1` to `2100000000`. The operation is not available for archived accounts.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Request body:** Body (wajib) — application/json: `LeverageDesiredRequest` {leverage_desired: integer}

**Halaman reference:** [https://www.exness-api.com/reference/account/patch-account-leverage-desired](https://www.exness-api.com/reference/account/patch-account-leverage-desired)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK. The response body is an empty JSON object. | `EmptyObjectResponse` |
| 400 | Check the account number, signing headers and JSON body. The signed method and body hash must match the request you send. Provide a leverage value available for this account. Archived accounts and accounts undergoing migration cannot change leverage. | `AccountBadRequest` |
| 401 | Authentication failed. Possible errors include: - `AUTH_INVALID_API_KEY`: the API key does not exist, is revoked or expired, the account is not available to the API key, the request comes from an IP address that the API key does not allow, or the request has no authentication headers - `AUTH_INVALID_SIGNATURE`: the signature is invalid, the timestamp is outside the allowed window, or the signed path differs from the transmitted path | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 403 | The API key is not allowed to perform this operation. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 404 | `NOT_FOUND` means the account was not found. Check the trading account number in the request path. | object {code: string enum=[NOT_FOUND], message: string} |
| 429 | The request limit was reached. The response may contain `1003 AUTH_RATE_LIMIT` or a different error body. If present, wait the number of seconds in the `Retry-After` header or until the timestamp in the `retry_after` field before retrying. |  anyOf[`GatewayRateLimitError` {code: integer(int32) enum=[1003], error_message: string enum=[AUTH_RATE_LIMIT], description: string, retry_after: string(date-time)}; ] |
| 500 | Internal server error. The response can have a numeric or string `code`. |  oneOf[object {code: integer enum=[3], error_message: string enum=[SYSTEM_INTERNAL_ERROR], description: string}; object {code: string enum=[INTERNAL_ERROR], message: string}] |
| 502 | The account update could not be confirmed. | object {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], description: string} |
| 503 | Service temporarily unavailable. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |

#### PATCH `/v1/accounts/{account_id}/execution_type` — Set execution type

`operationId`: `patchAccountExecutionType` tags: `Account Settings` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Sets the execution type of a trading account. :::info Use the host from the DNS widget Send this request to the **host shown in the DNS widget** in Key Management, **not** to the account Access Point. ::: Requires the **Trading Full Access** scope. `account_id` must be a trading account that the API key is allowed to access. A `200` response means the setting is applied. The platform does not retry failed requests. For a `4xx` error, fix the cause first. After a timeout, a `5xx` or a `503` response, you can repeat the same request: it is safe. The last accepted request wins: do not repeat an outdated value after you have sent a newer one. `EXN-IDEMPOTENCY-KEY` is required for signing. The operation is synchronous, does not deduplicate requests by this key and does not return `operation_id`. For rejected updates, see [Accounts Troubleshooting](/accounts/guides/troubleshooting). The account must not have a migration in progress. Allowed values: `INSTANT` or `MARKET`. Values are uppercase and case-sensitive. The operation is available only for accounts of the Pro type. The operation is not available for archived accounts.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Request body:** Body (wajib) — application/json: `ExecutionTypeRequest` {execution_type: string enum=[INSTANT, MARKET]}

**Halaman reference:** [https://www.exness-api.com/reference/account/patch-account-execution-type](https://www.exness-api.com/reference/account/patch-account-execution-type)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | OK. The response body is an empty JSON object. | `EmptyObjectResponse` |
| 400 | Check the account number, signing headers and JSON body. The signed method and body hash must match the request you send. Provide a supported execution type and verify that the account is eligible for the change. | `AccountBadRequest` |
| 401 | Authentication failed. Possible errors include: - `AUTH_INVALID_API_KEY`: the API key does not exist, is revoked or expired, the account is not available to the API key, the request comes from an IP address that the API key does not allow, or the request has no authentication headers - `AUTH_INVALID_SIGNATURE`: the signature is invalid, the timestamp is outside the allowed window, or the signed path differs from the transmitted path | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 403 | The API key is not allowed to perform this operation. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 404 | `NOT_FOUND` means the account was not found. Check the trading account number in the request path. | object {code: string enum=[NOT_FOUND], message: string} |
| 429 | The request limit was reached. The response may contain `1003 AUTH_RATE_LIMIT` or a different error body. If present, wait the number of seconds in the `Retry-After` header or until the timestamp in the `retry_after` field before retrying. |  anyOf[`GatewayRateLimitError` {code: integer(int32) enum=[1003], error_message: string enum=[AUTH_RATE_LIMIT], description: string, retry_after: string(date-time)}; ] |
| 500 | Internal server error. The response can have a numeric or string `code`. |  oneOf[object {code: integer enum=[3], error_message: string enum=[SYSTEM_INTERNAL_ERROR], description: string}; object {code: string enum=[INTERNAL_ERROR], message: string}] |
| 502 | The account update could not be confirmed. | object {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], description: string} |
| 503 | Service temporarily unavailable. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |

#### POST `/v1/accounts/{account_id}/deposit` — Deposit to a trial account

`operationId`: `depositTrialAccount` tags: `Trial Deposits` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Send a signed POST to the HTTPS host from the DNS widget in Key Management. The API key needs Trading Full Access and a grant for the trial account. The account must belong to the caller. The deposit uses the account currency. A `202` response means the request was accepted for processing. Crediting is asynchronous. Choose a new `EXN-IDEMPOTENCY-KEY` for each separate deposit. After a timeout or `503`, repeat the original request with the same account, amount and key and a fresh timestamp and signature. See [Trial Account Deposits](/accounts/guides/trial-deposits).

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `account_id` | path | ya | `UInt64String` | Trading account number (associated with API key) |

**Request body:** Body (wajib) — application/json: `TrialDepositRequest` {amount: string}

**Halaman reference:** [https://www.exness-api.com/reference/account/deposit-trial-account](https://www.exness-api.com/reference/account/deposit-trial-account)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 202 | Deposit accepted for asynchronous processing. | `EmptyObjectResponse` |
| 400 | Invalid request, invalid amount, inaccessible account, non-trial account or rejected deposit. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 401 | Authentication failed. Possible errors include: - `AUTH_INVALID_API_KEY`: the API key does not exist, is revoked or expired, the account is not available to the API key, the request comes from an IP address that the API key does not allow, or the request has no authentication headers - `AUTH_INVALID_SIGNATURE`: the signature is invalid, the timestamp is outside the allowed window, or the signed path differs from the transmitted path | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 403 | The API key is not allowed to perform this operation. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 429 | Deposit rate limit reached. The default limit is one request per 10 seconds per API key. | `GatewayRateLimitError` {code: integer(int32) enum=[1003], error_message: string enum=[AUTH_RATE_LIMIT], description: string, retry_after: string(date-time)} |
| 500 | Internal Server Error. The `description` ends with the hint to retry later or contact Support. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |
| 503 | Service temporarily unavailable. The deposit may already have been accepted. Retry the original request with the same idempotency key. | `ErrorResponseWithDescription` {code: integer(int32) enum=[2, 3, 1000, 1001, 1002, 3001], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE, SYSTEM_INTERNAL_ERROR, AUTH_INVALID_API_KEY, AUTH_INVALID_SIGNATURE, AUTH_PERMISSION_DENIED, REQUEST_INVALID_PARAMETERS], description: string} |

## 6. Partnership (Partner API) — Exness Partner API v1.1.0

File kontrak: [partnership.public.yaml](https://www.exness-api.com/openapi/partnership.public.yaml)

**Servers:** `https://{api_host}` (Replace the host with the Partnership API host provided for your access.)

**Tags:** `Partner`, `Campaigns`, `Reports`, `Rebates`, `Referral Agents`, `EXD`

### Aturan khusus Partnership

- **Scope:** operasi baca wajib scope `partnership.all:read`; operasi pengubah state wajib `partnership.all` (yang juga mencakup read). Key read-only tidak boleh mengubah campaign, rebate, referral-agent, atau komentar laporan. [5]
- **Konteks partner:** request berjalan dalam konteks partner pemilik API key; response hanya memuat resource yang boleh diakses key itu. Identifier yang tidak ada atau bukan milik partner dijawab `NotFound` bila error itu terdokumentasi untuk operasi tersebut. [5]
- **Pagination:** list dan report memakai offset pagination (`limit` + `offset`) kecuali dinyatakan lain; pertahankan filter tetap selama paging; data report bersifat eventually consistent dan tidak menyediakan snapshot stabil saat data berubah. [5]
- **Idempotency:** `idempotency_key` selalu string kosong. Transfer EXD ke klien memakai `operation_uid` pada body sebagai identitas retry; write lain tidak memakai kunci idempotency dan harus membaca state dulu setelah hasil tak diketahui. [5]
- **Domain:** partner link, campaign, reward order/reward, rebate (batch → row → payment), referral agent (link + agreement berversi), partner tier, dan progress reward. Glosarium lengkap ada di deskripsi YAML Partnership. [5]

### 6.1 Tabel semua operasi (58 operasi)

| # | Method | Path | `operationId` | Ringkasan | Halaman reference |
|---:|---|---|---|---|---|
| 1 | GET | `/v1/partnership/exd/partner-wallet` | `getExdPartnerWalletBalance` | Get EXD partner wallet balance | [ref](https://www.exness-api.com/reference/partnership/get-exd-partner-wallet-balance) |
| 2 | POST | `/v1/partnership/exd/transfers/clients` | `transferExdToClients` | Transfer EXD to clients | [ref](https://www.exness-api.com/reference/partnership/transfer-exd-to-clients) |
| 3 | GET | `/v1/partnership/campaigns/{campaign_code}` | `getCampaign` | Get campaign details | [ref](https://www.exness-api.com/reference/partnership/get-campaign) |
| 4 | PATCH | `/v1/partnership/campaigns/{campaign_code}` | `updateCampaign` | Update campaign | [ref](https://www.exness-api.com/reference/partnership/update-campaign) |
| 5 | GET | `/v1/partnership/campaigns` | `listCampaigns` | Get campaigns list | [ref](https://www.exness-api.com/reference/partnership/list-campaigns) |
| 6 | POST | `/v1/partnership/campaigns` | `createCampaign` | Create campaign | [ref](https://www.exness-api.com/reference/partnership/create-campaign) |
| 7 | POST | `/v1/partnership/campaigns/{campaign_code}/links` | `createCampaignLink` | Create campaign tracking link | [ref](https://www.exness-api.com/reference/partnership/create-campaign-link) |
| 8 | POST | `/v1/partnership/affiliation` | `checkPartnerAffiliation` | Check client affiliation | [ref](https://www.exness-api.com/reference/partnership/check-partner-affiliation) |
| 9 | POST | `/v1/partnership/partner/codes` | `createPartnerCode` | Create custom partner code | [ref](https://www.exness-api.com/reference/partnership/create-partner-code) |
| 10 | GET | `/v1/partnership/partner/default-link` | `getDefaultPartnerLink` | Get default partner link | [ref](https://www.exness-api.com/reference/partnership/get-default-partner-link) |
| 11 | GET | `/v1/partnership/partner/links` | `listPartnerLinks` | Get partner links list | [ref](https://www.exness-api.com/reference/partnership/list-partner-links) |
| 12 | GET | `/v1/partnership/partner-tier/partner-state` | `getPartnerTierState` | Get partner tier status | [ref](https://www.exness-api.com/reference/partnership/get-partner-tier-state) |
| 13 | GET | `/v1/partnership/partner-tier/tier/{tier_id}/fix-per-lot-matrix` | `getPartnerTierFixPerLotMatrix` | Get tier fixed-per-lot matrices | [ref](https://www.exness-api.com/reference/partnership/get-partner-tier-fix-per-lot-matrix) |
| 14 | GET | `/v1/partnership/partner-tier/tier-conditions` | `getPartnerTierConditions` | Get tier qualification requirements | [ref](https://www.exness-api.com/reference/partnership/get-partner-tier-conditions) |
| 15 | GET | `/v1/partnership/lot-commission` | `getLotCommission` | Get reward rates per lot | [ref](https://www.exness-api.com/reference/partnership/get-lot-commission) |
| 16 | GET | `/v1/partnership/referral-agent-links` | `listReferralAgentLinks` | Get referral-agent links list | [ref](https://www.exness-api.com/reference/partnership/list-referral-agent-links) |
| 17 | POST | `/v1/partnership/referral-agent-links` | `createReferralAgentLink` | Add referral agent | [ref](https://www.exness-api.com/reference/partnership/create-referral-agent-link) |
| 18 | GET | `/v1/partnership/referral-agent-links/{agent_link_id}` | `getReferralAgentLink` | Get referral-agent details | [ref](https://www.exness-api.com/reference/partnership/get-referral-agent-link) |
| 19 | PATCH | `/v1/partnership/referral-agent-links/{agent_link_id}` | `updateReferralAgentLink` | Rename referral-agent link | [ref](https://www.exness-api.com/reference/partnership/update-referral-agent-link) |
| 20 | POST | `/v1/partnership/referral-agent-links/{agent_link_id}/archive` | `archiveReferralAgentLink` | Archive referral-agent link | [ref](https://www.exness-api.com/reference/partnership/archive-referral-agent-link) |
| 21 | GET | `/v1/partnership/autorebates` | `listRebates` | Get rebate batches list | [ref](https://www.exness-api.com/reference/partnership/list-rebates) |
| 22 | GET | `/v1/partnership/autorebates/clients` | `listRebateClients` | Get rebate client accounts list | [ref](https://www.exness-api.com/reference/partnership/list-rebate-clients) |
| 23 | PATCH | `/v1/partnership/autorebates/clients` | `updateRebateClients` | Set rebate percentage for client accounts | [ref](https://www.exness-api.com/reference/partnership/update-rebate-clients) |
| 24 | PATCH | `/v1/partnership/autorebates/clients/{client_account}` | `updateRebateClient` | Update rebate settings for a client account | [ref](https://www.exness-api.com/reference/partnership/update-rebate-client) |
| 25 | GET | `/v1/partnership/autorebates/groups` | `listRebateGroups` | Get rebate groups list | [ref](https://www.exness-api.com/reference/partnership/list-rebate-groups) |
| 26 | POST | `/v1/partnership/autorebates/groups` | `createRebateGroup` | Create rebate group | [ref](https://www.exness-api.com/reference/partnership/create-rebate-group) |
| 27 | GET | `/v1/partnership/autorebates/groups/{group_id}` | `getRebateGroup` | Get rebate group details | [ref](https://www.exness-api.com/reference/partnership/get-rebate-group) |
| 28 | PATCH | `/v1/partnership/autorebates/groups/{group_id}` | `updateRebateGroup` | Update rebate group | [ref](https://www.exness-api.com/reference/partnership/update-rebate-group) |
| 29 | DELETE | `/v1/partnership/autorebates/groups/{group_id}` | `deleteRebateGroup` | Delete rebate group | [ref](https://www.exness-api.com/reference/partnership/delete-rebate-group) |
| 30 | GET | `/v1/partnership/autorebates/groups/{group_id}/clients` | `listRebateGroupClients` | Get rebate group client accounts list | [ref](https://www.exness-api.com/reference/partnership/list-rebate-group-clients) |
| 31 | POST | `/v1/partnership/autorebates/groups/{group_id}/clients` | `addRebateGroupClients` | Add clients to rebate group | [ref](https://www.exness-api.com/reference/partnership/add-rebate-group-clients) |
| 32 | DELETE | `/v1/partnership/autorebates/groups/{group_id}/clients` | `removeRebateGroupClients` | Remove clients from rebate group | [ref](https://www.exness-api.com/reference/partnership/remove-rebate-group-clients) |
| 33 | GET | `/v1/partnership/autorebates/groups/{group_id}/rules` | `listRebateGroupRules` | Get rebate group rules | [ref](https://www.exness-api.com/reference/partnership/list-rebate-group-rules) |
| 34 | POST | `/v1/partnership/autorebates/groups/{group_id}/rules` | `createRebateGroupRule` | Create rebate group rule | [ref](https://www.exness-api.com/reference/partnership/create-rebate-group-rule) |
| 35 | PATCH | `/v1/partnership/autorebates/groups/rules/{rule_id}` | `updateRebateGroupRule` | Update rebate group rule | [ref](https://www.exness-api.com/reference/partnership/update-rebate-group-rule) |
| 36 | DELETE | `/v1/partnership/autorebates/groups/rules/{rule_id}` | `deleteRebateGroupRule` | Delete rebate group rule | [ref](https://www.exness-api.com/reference/partnership/delete-rebate-group-rule) |
| 37 | GET | `/v1/partnership/autorebates/history` | `listRebateHistory` | Get rebate history | [ref](https://www.exness-api.com/reference/partnership/list-rebate-history) |
| 38 | GET | `/v1/partnership/autorebates/payments` | `listRebatePayments` | Get rebate payments list | [ref](https://www.exness-api.com/reference/partnership/list-rebate-payments) |
| 39 | GET | `/v1/partnership/autorebates/payments/{payment_id}/rebate-rows` | `listRebatePaymentRebateRows` | Get rebate payment rows | [ref](https://www.exness-api.com/reference/partnership/list-rebate-payment-rebate-rows) |
| 40 | GET | `/v1/partnership/autorebates/{rebate_id}/aggregates` | `listRebateAggregates` | Get grouped rebate batch totals | [ref](https://www.exness-api.com/reference/partnership/list-rebate-aggregates) |
| 41 | GET | `/v1/partnership/autorebates/{rebate_id}/clients` | `listRebateClientsByRebate` | Get rebate batch account rows | [ref](https://www.exness-api.com/reference/partnership/list-rebate-clients-by-rebate) |
| 42 | PATCH | `/v1/partnership/autorebates/{rebate_id}/clients` | `updateRebateRowDestinations` | Update rebate row destinations | [ref](https://www.exness-api.com/reference/partnership/update-rebate-row-destinations) |
| 43 | GET | `/v1/partnership/reports/clients` | `listReportClients` | Get clients report | [ref](https://www.exness-api.com/reference/partnership/list-report-clients) |
| 44 | GET | `/v1/partnership/reports/rewards` | `listRewardReports` | Get reward history | [ref](https://www.exness-api.com/reference/partnership/list-reward-reports) |
| 45 | GET | `/v1/partnership/reports/rewards/secondlevel` | `listSecondLevelRewardReports` | Get second-level reward history | [ref](https://www.exness-api.com/reference/partnership/list-second-level-reward-reports) |
| 46 | GET | `/v1/partnership/reports/clients/accounts` | `listReportClientAccounts` | Get client accounts report | [ref](https://www.exness-api.com/reference/partnership/list-report-client-accounts) |
| 47 | GET | `/v1/partnership/reports/clients/accounts/second-level` | `listSecondLevelReportClientAccounts` | Get second-level client accounts report | [ref](https://www.exness-api.com/reference/partnership/list-second-level-report-client-accounts) |
| 48 | POST | `/v1/partnership/reports/clients/comment` | `createReportClientComment` | Set client account comment | [ref](https://www.exness-api.com/reference/partnership/create-report-client-comment) |
| 49 | GET | `/v1/partnership/reports/clients/registrations/byday` | `listDailyClientRegistrations` | Get daily client registration counts | [ref](https://www.exness-api.com/reference/partnership/list-daily-client-registrations) |
| 50 | GET | `/v1/partnership/reports/clients/subpartners` | `listSubpartnerReports` | Get subpartners report | [ref](https://www.exness-api.com/reference/partnership/list-subpartner-reports) |
| 51 | GET | `/v1/partnership/reports/conversion` | `listConversionReports` | Get performance statistics (conversion) | [ref](https://www.exness-api.com/reference/partnership/list-conversion-reports) |
| 52 | GET | `/v1/partnership/reports/conversion/campaign/{campaign_code}` | `getCampaignConversionReport` | Get performance statistics (campaign) | [ref](https://www.exness-api.com/reference/partnership/get-campaign-conversion-report) |
| 53 | GET | `/v1/partnership/reports/ib/performance` | `getIbPerformanceReport` | Get performance statistics (IB) | [ref](https://www.exness-api.com/reference/partnership/get-ib-performance-report) |
| 54 | GET | `/v1/partnership/reports/orders` | `listOrderReports` | Get client transactions | [ref](https://www.exness-api.com/reference/partnership/list-order-reports) |
| 55 | GET | `/v1/partnership/reports/orders/pending` | `listPendingOrderReports` | Get transactions pending payment | [ref](https://www.exness-api.com/reference/partnership/list-pending-order-reports) |
| 56 | GET | `/v1/partnership/reports/progress-reward` | `listProgressRewardReports` | Get progress rewards list | [ref](https://www.exness-api.com/reference/partnership/list-progress-reward-reports) |
| 57 | GET | `/v1/partnership/reports/progress-reward/{compensation_id}/detailed` | `getProgressRewardDetails` | Get progress reward calculation details | [ref](https://www.exness-api.com/reference/partnership/get-progress-reward-details) |
| 58 | GET | `/v1/partnership/partner/summary` | `getPartnerSummary` | Get partner summary | [ref](https://www.exness-api.com/reference/partnership/get-partner-summary) |

### 6.2 Detail tiap operasi

#### GET `/v1/partnership/exd/partner-wallet` — Get EXD partner wallet balance

`operationId`: `getExdPartnerWalletBalance` tags: `EXD` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return the current balance, incoming EXD total, and EXD transfer availability for the partner associated with your API key. Required scopes: - read: `partnership.all:read` or `partnership.all`. Business rules: - Send the signed GET request without query parameters or a request body. - Check `service_enabled` to see whether EXD transfers are enabled for your partner account. - If EXD transfers are disabled, the API returns HTTP 200 with `service_enabled: false` and both balances are `"0.00"`. - Both balances are decimal strings. Parse them as decimals and allow a variable number of decimal places. - A positive current balance does not guarantee a transfer will succeed. Transfers also check client eligibility and funds needed for unfinished transfers. Rate limits: - This operation counts toward the shared [Partnership API rate limit](/partnership/guides/api-configuration-and-limits). Consistency and recovery notes: - For temporary errors, retry with backoff and fresh authentication headers. Honor `Retry-After` when returned. For authentication or access errors, correct the cause before retrying.

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-exd-partner-wallet-balance](https://www.exness-api.com/reference/partnership/get-exd-partner-wallet-balance)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | EXD partner wallet balance and transfer availability. | `ExdPartnerWallet` {current_balance:  allOf[`DecimalString`], income_balance:  allOf[`DecimalString`], service_enabled: boolean, currency: string enum=[EXD]} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/exd/transfers/clients` — Transfer EXD to clients

`operationId`: `transferExdToClients` tags: `EXD` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Transfer EXD from your partner wallet to one or more eligible referred clients. The `amount` applies to each recipient. Required scopes: - write: `partnership.all`. Business rules: - EXD transfers must be enabled for your partner account. - Use the authenticated partner's UID. You can get it from the `uid` field returned by `GET /v1/partnership/partner/summary`. - Provide 1 to 100 distinct client UIDs. Every client must be referred by you and eligible to receive EXD. - The amount must be greater than zero and have at most two decimal places. The total is `amount` multiplied by the number of recipients. Your available EXD balance must cover the total after accounting for unfinished transfers. - Sign the request as usual for the Partnership API. The request body does not require a separate verification token. Rate limits: - This operation has a dedicated rate limit of 20 requests per minute per API key. Honor `Retry-After` when returned. Consistency and recovery notes: - A successful response returns the operation and its current status. `PENDING` means processing is still in progress. `SUCCESS` means all transfers succeeded, `PARTIAL_SUCCESS` means some succeeded, and `ERROR` means all failed. - Generate a new `operation_uid` for each new transfer. If the outcome is unknown after a timeout or connection failure, retry with the same body and a fresh signature. The same partner and `operation_uid` identify the existing operation, whose current status can differ from the original response. Possible errors: - `InvalidOperationError` (400): Check that the partner UID matches your account, the recipients are eligible referred clients, and the operation UID was generated for this transfer. - `NotEnoughFundsError` (400): Check your available EXD balance, including transfers still in progress. - `PermissionDenied` (403): Check whether EXD transfers are enabled for your partner account. - `ValidationError` (422): Correct the invalid request fields using `details`.

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: `ExdClientTransferRequest` {operation_uid: string(uuid), partner_uid: string(uuid), client_uids: array of string(uuid), amount: ['string', 'number'], currency: string enum=[EXD] default='EXD'}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/transfer-exd-to-clients](https://www.exness-api.com/reference/partnership/transfer-exd-to-clients)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | The transfer operation and its current status. | `ExdClientTransferOperation` {idempotency_key: string(uuid), partner_uid: string(uuid), operation_type: string enum=[CLIENT], total_amount: string, status: string enum=[PENDING, SUCCESS, PARTIAL_SUCCESS, ERROR], created: string(date-time), updated: string(date-time)} |
| 400 | Invalid request, invalid transfer, or insufficient EXD balance. |  oneOf[object {code: integer enum=[3001], error_message: string enum=[REQUEST_INVALID_PARAMETERS], description: string}; object {code: string enum=[InvalidOperationError, NotEnoughFundsError], message: string, details: object}] |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 422 | One or more request fields are invalid. | object {code: string enum=[ValidationError], message: string, details: array of `ErrorDetail` {field: string, code: string, message: string}} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/campaigns/{campaign_code}` — Get campaign details

`operationId`: `getCampaign` tags: `Campaigns` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Retrieve one campaign by `campaign_code`, including its metadata, reward schema, base link, and campaign links. Use this operation before editing a campaign or displaying its current configuration. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `campaign_code` | path | ya | string | Stable campaign identifier returned by the campaign list and accepted by campaign-specific operations. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-campaign](https://www.exness-api.com/reference/partnership/get-campaign)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {campaign_code: string, title: string, link_count: integer, archived: boolean, is_blocked: boolean, base_link: string, created: string(date-time), links: array of object {link: string, platform: string, os: string, tags: array of string}, reward_schema: string enum=[revenue_share, cpa]} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### PATCH `/v1/partnership/campaigns/{campaign_code}` — Update campaign

`operationId`: `updateCampaign` tags: `Campaigns` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Change the title, description, or archived state of a campaign. An archived campaign cannot be updated. The response returns the campaign after the update; read it again after an unknown write outcome before deciding whether to retry. Required scopes: - write: `partnership.all`. Runtime restrictions: - The campaign must belong to the partner associated with the API key. Archived campaigns cannot be updated. Rules: - `title`, when supplied, can contain up to 100 characters. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The current Partnership API does not provide idempotent-write semantics. After a timeout or connection failure, read the affected resource or list before deciding whether to retry. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound` - `NotUnique`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `campaign_code` | path | ya | string | Stable campaign identifier returned by the campaign list and accepted by campaign-specific operations. |

**Request body:** Body (wajib) — application/json: object {title: string, description: string, archived: boolean}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/update-campaign](https://www.exness-api.com/reference/partnership/update-campaign)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {campaign_code: string, title: string, link_count: integer, archived: boolean, is_blocked: boolean, base_link: string, created: string(date-time), links: array of object {link: string, platform: string, os: string, tags: array of string}, reward_schema: string enum=[revenue_share, cpa]} |
| 400 | Invalid campaign or campaign-link request, including the conflicts and limits declared by the operation. The response uses the numeric request-processing or Partnership string-code envelope. | `CampaignUpdateBadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/campaigns` — Get campaigns list

`operationId`: `listCampaigns` tags: `Campaigns` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List campaigns for the selected reward model, including their links and archive state. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `reward_schema` | query | tidak | string enum=[revenue_share, cpa] default='revenue_share' | Return campaigns for this reward model. |
| `archived` | query | tidak | boolean | Filter campaigns by their archived state. |
| `is_blocked` | query | tidak | boolean | Filter by whether the partner link/code is blocked. |
| `is_custom` | query | tidak | boolean | Filter by whether the link is a custom partner code. |
| `partner_code` | query | tidak | array of string | Filter campaigns by partner-link codes. Send a comma-separated list. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-campaigns](https://www.exness-api.com/reference/partnership/list-campaigns)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {campaign_code: string, title: string, link_count: integer, archived: boolean, base_link: string, link_code: string, created: string(date-time), links: array of object {link: string, platform: string, os: string, tags: array of string, link_code: ['string', 'null'], is_blocked: boolean, is_custom: boolean}, reward_schema: string enum=[revenue_share, cpa]}, totals: object {count: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/campaigns` — Create campaign

`operationId`: `createCampaign` tags: `Campaigns` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Create a campaign and its initial tracking link. Supply the campaign metadata and reward schema, then use the returned `campaign_code` for subsequent campaign and reporting requests. Required scopes: - write: `partnership.all`. Rules: - `title` can contain up to 100 characters. - `description`, when supplied, can contain up to 32 characters. - `partner_code`, when supplied, can contain up to 10 characters. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The current Partnership API does not provide idempotent-write semantics. After a timeout or connection failure, read the affected resource or list before deciding whether to retry. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound` - `NotUnique` - `ManyItems`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: object {title: string, description: string, reward_schema: string enum=[revenue_share, cpa] default='revenue_share', partner_code: string}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/create-campaign](https://www.exness-api.com/reference/partnership/create-campaign)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {campaign_code: string, title: string, link_count: integer, archived: boolean, base_link: string, link_code: string, created: string(date-time), links: array of object {link: string, platform: string, os: string, tags: array of string, link_code: ['string', 'null'], is_blocked: boolean, is_custom: boolean}, reward_schema: string enum=[revenue_share, cpa]} |
| 400 | Invalid campaign or campaign-link request, including the conflicts and limits declared by the operation. The response uses the numeric request-processing or Partnership string-code envelope. | `CampaignCreateBadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/campaigns/{campaign_code}/links` — Create campaign tracking link

`operationId`: `createCampaignLink` tags: `Campaigns` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Create an additional tracking link for an existing campaign. The response contains the generated URL, link code, platform, operating-system, and tag attributes used for campaign attribution. Required scopes: - write: `partnership.all`. Runtime restrictions: - `campaign_code` must identify a campaign belonging to the partner associated with the API key. Otherwise, the operation returns `NotFound`. Rules: - `platform`, when supplied, must be `mobile`; `os`, when supplied, must be `ios` or `android`. - You can provide up to five `tags`. Each tag must contain one to 16 ASCII letters or digits. - `partner_code`, when supplied, can contain up to 10 characters. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The current Partnership API does not provide idempotent-write semantics. After a timeout or connection failure, read the affected resource or list before deciding whether to retry. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound` - `NotUnique` - `ManyItems`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `campaign_code` | path | ya | string | Stable campaign identifier returned by the campaign list and accepted by campaign-specific operations. |

**Request body:** Body (wajib) — application/json: object {domain: string, page: string, platform: string enum=[mobile], os: string enum=[ios, android], tags: array of string, partner_code: string}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/create-campaign-link](https://www.exness-api.com/reference/partnership/create-campaign-link)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {link: string, platform: string, os: string, tags: array of string, link_code: ['string', 'null'], is_blocked: boolean, is_custom: boolean} |
| 400 | Invalid campaign or campaign-link request, including the conflicts and limits declared by the operation. The response uses the numeric request-processing or Partnership string-code envelope. | `CampaignCreateBadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/affiliation` — Check client affiliation

`operationId`: `checkPartnerAffiliation` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Check whether the client identified by email is affiliated with the partner. The response indicates the affiliation result and, when available, returns the client identifier and associated account numbers. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. - An additional limit of **100 requests per 60 seconds** applies to this operation. Both limits apply. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: object {email: string(email)}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/check-partner-affiliation](https://www.exness-api.com/reference/partnership/check-partner-affiliation)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {affiliation: boolean, accounts: array of string, client_uid: ['string', 'null']} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/partner/codes` — Create custom partner code

`operationId`: `createPartnerCode` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Create a unique custom partner code that can be included in a partner link used for client acquisition, optionally bound to a partner account. The response returns the created partner link with that custom partner code. Required scopes: - write: `partnership.all`. Runtime restrictions: - The partner must be permitted to create partner codes. Rules: - A partner can have up to 20 active custom partner codes. - `partner_code` must contain 3 to 10 lowercase Latin letters, digits, underscores, or hyphens. A numeric-only code and a code beginning with `c_` are not allowed. - The code must be unique and must not contain terms prohibited by the service, including explicit language or Exness-related terms. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The current Partnership API does not provide idempotent-write semantics. After a timeout or connection failure, read the affected resource or list before deciding whether to retry. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: object {partner_code: string, account: integer}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/create-partner-code](https://www.exness-api.com/reference/partnership/create-partner-code)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `PartnerCodeCreateResponse` |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/partner/default-link` — Get default partner link

`operationId`: `getDefaultPartnerLink` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return the partner’s default public link as both a complete URL and its domain, path, and code components. Use it when an integration needs the standard link without selecting a custom code. Required scopes: - read: `partnership.all:read` or `partnership.all`. Runtime restrictions: - To retrieve your default partner link, complete the identity verification required for your partner account in your country. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - For temporary errors, retry the request with backoff and fresh authentication headers. Honor `Retry-After` when returned. For authentication or access errors, correct the cause before retrying. See [Troubleshooting](/partnership/guides/troubleshooting) for code-specific actions. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-default-partner-link](https://www.exness-api.com/reference/partnership/get-default-partner-link)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {full_default_link: string, domain: string, code: string, path: string, url: string} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/partner/links` — Get partner links list

`operationId`: `listPartnerLinks` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List partner link codes and their reward schema, default, blocked, custom, and account-binding attributes. Use this list to select a valid link for campaigns or client acquisition. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - `exclude_ra=true` removes referral-agent links from the returned list. - Returned links are ordered with default links first, then custom links, then by link code. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `is_blocked` | query | tidak | boolean | Return only blocked links when `true`, or only non-blocked links when `false`. |
| `exclude_ra` | query | tidak | boolean | When `true`, exclude referral-agent links from the returned list. |
| `reward_schema` | query | tidak | string enum=[revenue_share, cpa] | Return only links for the selected reward schema. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-partner-links](https://www.exness-api.com/reference/partnership/list-partner-links)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {reward_schema: string, link_code: string, is_default: boolean, is_blocked: boolean, is_custom: boolean, partner_account: ['string', 'null']}, total: integer} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/partner-tier/partner-state` — Get partner tier status

`operationId`: `getPartnerTierState` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return the partner’s current tier, client and volume values, grace-period information, and second-level availability. Use it to display the current tier state. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - For temporary errors, retry the request with backoff and fresh authentication headers. Honor `Retry-After` when returned. For authentication or access errors, correct the cause before retrying. See [Troubleshooting](/partnership/guides/troubleshooting) for code-specific actions. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-partner-tier-state](https://www.exness-api.com/reference/partnership/get-partner-tier-state)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `PartnerTierState` {clients_count: integer, usd_volume: number, subpartners_count: integer, subpartners_usd_volume: number, registered_dt: string(date-time), tier_id: integer, tier_name: string, tier_group: string, tier_order: integer, grace_period_start_dt: ['string', 'null'](date-time), grace_period_finish_dt: ['string', 'null'](date-time), is_second_lvl: boolean, ib_candidate:  oneOf[`IBCandidate` {kyc_passed: boolean, clients: boolean, ready_for_promotion: boolean, promoted: boolean}; null], commission: object, is_ib: boolean, qualification_tier: ['object', 'null'] {id: integer, name: string, group: string, order: integer}, last_grace_period_status: ['string', 'null']} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/partner-tier/tier/{tier_id}/fix-per-lot-matrix` — Get tier fixed-per-lot matrices

`operationId`: `getPartnerTierFixPerLotMatrix` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return fixed-per-lot reward matrices for the requested tier. The `raw` and `zero` matrices apply to their respective client trading-account types: the matrix for the account on which a client trades is used to calculate the reward. Each matrix is grouped by instrument group and symbol, and includes first-level and, when available, second-level reward per lot. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `tier_id` | path | ya | integer | Partner-tier identifier returned in the partner tier state and used to select the corresponding fixed-per-lot matrix. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-partner-tier-fix-per-lot-matrix](https://www.exness-api.com/reference/partnership/get-partner-tier-fix-per-lot-matrix)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `FixPerLotMatrix` {raw: array of `FixPerLotGroup` {name: string, symbols: array of string, tiers: array of `FixPerLotTierReward` {tier_id: integer, tier_name: string, first_level: number, second_level: ['number', 'null']}}, zero: array of `FixPerLotGroup` {name: string, symbols: array of string, tiers: array of `FixPerLotTierReward` {tier_id: integer, tier_name: string, first_level: number, second_level: ['number', 'null']}}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/partner-tier/tier-conditions` — Get tier qualification requirements

`operationId`: `getPartnerTierConditions` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List partner tiers with the client, subpartner, and volume thresholds used for tier qualification. Compare these thresholds with the current partner tier state to assess qualification progress. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `page` | query | tidak | integer default=1 | Page number, starting at 1. |
| `page_size` | query | tidak | integer default=100 | Maximum number of tiers on a page. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-partner-tier-conditions](https://www.exness-api.com/reference/partnership/get-partner-tier-conditions)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `TierConditionsResponse` {data: array of `TierConditionsRow` {id: integer, name: string, group: string, order: integer, commission: object {formula_forex: array of ['integer', 'null'], formula_classic_v2: array of ['integer', 'null']}, conditions: array of object {id: integer, usd_volume: number, subpartners_usd_volume: number, clients_count: integer, subpartners_count: integer, is_discretionary: boolean, is_ib: boolean, is_second_level: boolean}}, meta: `TierConditionsMeta` {count: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/lot-commission` — Get reward rates per lot

`operationId`: `getLotCommission` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return the per-lot reward rates needed to calculate an expected reward for a selected client trading-account type and trading instrument. This operation accepts `account_type` and `symbol`; it does not accept a number of lots or return a final reward amount. `multipliers` contains the available reward-per-lot rates for the requested account type and instrument, keyed by lowercase tier name. To estimate the reward for your current tier, obtain `tier_name` from `GET /v1/partnership/partner-tier/partner-state` and convert it to lowercase (for example, `Bronze` to `bronze`). Look up that key in `multipliers` and multiply the returned rate by the number of lots. If the key is absent, the rate is unavailable in this response; do not treat it as zero. Required scopes: - read: `partnership.all:read` or `partnership.all`. Runtime restrictions: - Rates are retrieved using the partner's country. Rules: - For revenue-share (spread-share) account types, a calculated total is an estimate and can vary with spread. - For fixed-per-lot account types, `multipliers` contains fixed per-lot rates. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `symbol` | query | ya | string | Trading instrument for which to calculate commission per lot. |
| `account_type` | query | ya | string | Client trading account type for which to calculate commission per lot. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-lot-commission](https://www.exness-api.com/reference/partnership/get-lot-commission)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {account_type: string, symbol: string, multipliers: object} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/referral-agent-links` — Get referral-agent links list

`operationId`: `listReferralAgentLinks` tags: `Referral Agents` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List referral-agent links with their lifecycle status, attributed-client count, current reward-share percentage, shared-report configuration, and available reward totals. Use the returned link identifiers to read, rename, or archive a link. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of links to return. |
| `offset` | query | tidak | integer default=0 | Number of links to skip. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-referral-agent-links](https://www.exness-api.com/reference/partnership/list-referral-agent-links)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `ReferralAgentLinkListResponse` {data: array of `ReferralAgentListItem` {id: integer, uid: string(uuid), alias: string, account: string, partner_account: string, link_code: string, status: string enum=[ACTIVE, ARCHIVED, BLOCKED, COMMISSION_RESTRICTED], share_perc: number, clients: integer, shared_reports: array of string enum=[REWARD_HISTORY, CLIENT_ACC_LIST], agent_commission_usd: ['number', 'null'], reward_usd: ['number', 'null'], created: string(date-time)}, totals: `CountTotals` {count: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/referral-agent-links` — Add referral agent

`operationId`: `createReferralAgentLink` tags: `Referral Agents` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Set up a referral agent for the person identified by email by creating a dedicated master-partner-owned link and assigning a partner-visible alias. The referral agent must satisfy the service eligibility checks; the response returns the new link and the agent's current commercial configuration. Required scopes: - write: `partnership.all`. Runtime restrictions: - `email` must identify an existing registered user who has completed the required KYC. - The referral agent cannot be the same person as the partner creating the link. - `alias` must be unique within the partner's referral-agent links. Rules: - `alias` must not exceed 50 characters. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. - An additional limit of **5 requests per 60 seconds** applies to this operation. Both limits apply. Consistency and recovery notes: - The current Partnership API does not provide idempotent-write semantics. After a timeout or connection failure, read the affected resource or list before deciding whether to retry. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: object {alias: string, email: string(email)}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/create-referral-agent-link](https://www.exness-api.com/reference/partnership/create-referral-agent-link)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `ReferralAgentLinkDetails` {id: integer, alias: string, link_code: string, email: ['string', 'null'](email), account: string, partner_account: string, status: string enum=[ACTIVE, ARCHIVED, BLOCKED, COMMISSION_RESTRICTED], share_perc: number, shared_reports: array of string enum=[REWARD_HISTORY, CLIENT_ACC_LIST]} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/referral-agent-links/{agent_link_id}` — Get referral-agent details

`operationId`: `getReferralAgentLink` tags: `Referral Agents` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return one referral agent's configuration, including the dedicated link, agent account, master partner account, status, current reward-share percentage, and shared-report configuration. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `agent_link_id` | path | ya | integer | Referral-agent link identifier returned when the referral agent is created or listed. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-referral-agent-link](https://www.exness-api.com/reference/partnership/get-referral-agent-link)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `ReferralAgentLinkDetails` {id: integer, alias: string, link_code: string, email: ['string', 'null'](email), account: string, partner_account: string, status: string enum=[ACTIVE, ARCHIVED, BLOCKED, COMMISSION_RESTRICTED], share_perc: number, shared_reports: array of string enum=[REWARD_HISTORY, CLIENT_ACC_LIST]} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### PATCH `/v1/partnership/referral-agent-links/{agent_link_id}` — Rename referral-agent link

`operationId`: `updateReferralAgentLink` tags: `Referral Agents` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Rename a referral-agent link. This operation changes only the alias and returns the link identifier with the saved alias; it does not change reward-share terms or shared-report configuration. Required scopes: - write: `partnership.all`. Runtime restrictions: - The referral-agent link must belong to the partner associated with the API key. - The link can be renamed when its status is `ACTIVE`, `ARCHIVED`, or `COMMISSION_RESTRICTED`. - The new alias must be unique within the partner's referral-agent links. Rules: - `alias` must contain 1 to 50 characters. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The current Partnership API does not provide idempotent-write semantics. After a timeout or connection failure, read the affected resource or list before deciding whether to retry. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `agent_link_id` | path | ya | integer | Referral-agent link identifier returned when the referral agent is created or listed. |

**Request body:** Body (wajib) — application/json: object {alias: string}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/update-referral-agent-link](https://www.exness-api.com/reference/partnership/update-referral-agent-link)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `ReferralAgentLinkUpdateResult` {id: integer, alias: string} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/referral-agent-links/{agent_link_id}/archive` — Archive referral-agent link

`operationId`: `archiveReferralAgentLink` tags: `Referral Agents` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Archive an active referral-agent link. Archiving deactivates the associated rebate group. When an active reward-share agreement exists, it ends on the following day and is replaced with a zero-reward-share agreement. Required scopes: - write: `partnership.all`. Runtime restrictions: - The referral-agent link must belong to the partner associated with the API key. - Only a link with status `ACTIVE` can be archived. Rules: - Archiving deactivates the rebate group associated with the referral-agent link. - A current reward-share agreement, when present, ends on the following day; a subsequent agreement has zero reward share. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. - An additional limit of **60 requests per 60 seconds** applies to this operation. Both limits apply. Consistency and recovery notes: - The operation is not idempotent. After a timeout or connection failure, retrieve the link and confirm its status before retrying; a successfully archived link is no longer eligible for this operation. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `agent_link_id` | path | ya | integer | Referral-agent link identifier returned when the referral agent is created or listed. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/archive-referral-agent-link](https://www.exness-api.com/reference/partnership/archive-referral-agent-link)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 204 | Referral-agent link archived successfully. | — |

#### GET `/v1/partnership/autorebates` — Get rebate batches list

`operationId`: `listRebates` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List generated rebate batches by period and processing status. Each row summarizes client counts, reward amounts, rebate amounts, and the associated rebate group. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `date_from` | query | tidak | string(date) | Filter by rebate period end date (period_end_date), on or after this date. Use YYYY-MM-DD. |
| `date_to` | query | tidak | string(date) | Filter by rebate period end date (period_end_date), on or before this date. Use YYYY-MM-DD. |
| `group_id` | query | tidak | array of integer | Filter by rebate group IDs. Send one ID or multiple IDs separated by commas. |
| `status` | query | tidak | array of string | Filter by rebate batch status. Send one status or multiple statuses separated by commas. |
| `rebate_period` | query | tidak | array of string | Filter by rebate period (DAILY, WEEKLY or MONTHLY). Send one value or multiple values separated by commas. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: period_end_date, date, clients_count, clients_approved_count, reward_usd, topay_rebate_usd, status, group_name |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebates](https://www.exness-api.com/reference/partnership/list-rebates)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, clients_count: integer, clients_approved_count: integer, clients_rejected_count: integer, reward_usd: number, topay_rebate_usd: number, status: string, rejected_rebate_usd: number, error_rebate_usd: number, processed_rebate_usd: number, group_id: ['integer', 'null'], group_name: ['string', 'null'], clients_pending_count: integer, pending_reward_usd: number, clients_accounts_count: integer, period_start_date: ['string', 'null'](date), period_end_date: ['string', 'null'](date), rebate_period: string}, totals: object {count: integer, clients_pending_count: ['integer', 'null'], topay_rebate_usd: number, pending_rebate_usd: number, pending_reward_usd: number, reward_usd: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/autorebates/clients` — Get rebate client accounts list

`operationId`: `listRebateClients` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List client trading accounts available for rebate settings, including their assigned group, rebate percentage, accumulated reward, paid rebate, and destination account. Use filters to locate clients before inspecting a group or reviewing their rebate configuration. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `client_account_type` | query | tidak | array of string | Return only rows for the specified client trading account types. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `partner_code` | query | tidak | array of string | Return only rows attributed through the specified partner link codes. |
| `group_id` | query | tidak | array of integer | Return only rows belonging to the specified rebate groups. |
| `country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `client_account` | query | tidak | array of string | Return only rows for the specified client trading account numbers. |
| `client_uid` | query | tidak | array of string | Return only rows for the specified referred-client identifiers. |
| `date_from` | query | tidak | string(date) | Client registration date from, in YYYY-MM-DD format. |
| `date_to` | query | tidak | string(date) | Client registration date to, in YYYY-MM-DD format. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: partner_uid, group_title, group_type, clients_count, created, is_default, group_name, client_account_type, destination_client_account, partner_account, partner_code, client_account, client_uid, reg_date, rebate_percent, volume_lots, volume_usd, reward_usd, processed_rebate_usd, country, rebate_size |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-clients](https://www.exness-api.com/reference/partnership/list-rebate-clients)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, client_uid: ['string', 'null'], partner_account: string, client_account: string, group_id: ['integer', 'null'], volume_lots: ['number', 'null'], volume_usd: ['number', 'null'], reward: ['number', 'null'], reward_usd: ['number', 'null'], processed_rebate: number, processed_rebate_usd: number, rebate_percent: number, rebate_group_percent: ['integer', 'null'], group_title: ['string', 'null'], client_account_type: string, country: string, partner_currency: string, partner_code: ['string', 'null'], reg_date: string(date), destination_client_account: ['string', 'null'], rebate_size: ['object', 'null'] {min: number, max: number}}, totals: object {count: integer, group_title: ['string', 'null'], assign_clients_count: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### PATCH `/v1/partnership/autorebates/clients` — Set rebate percentage for client accounts

`operationId`: `updateRebateClients` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Apply the same rebate percentage to multiple client trading accounts. This removes each account from its rebate group. Check the updated rebate settings and group membership afterward. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: object {client_account: array of integer, rebate_percent: number}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/update-rebate-clients](https://www.exness-api.com/reference/partnership/update-rebate-clients)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Client settings updated. | — |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### PATCH `/v1/partnership/autorebates/clients/{client_account}` — Update rebate settings for a client account

`operationId`: `updateRebateClient` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Change the rebate percentage or the account that receives rebates for a single client trading account. If you change `rebate_percent`, also send the current `destination_client_account` (or null if no separate payout account is set). Omitting it clears the saved destination. A null `rebate_percent` leaves the percentage unchanged. A destination account must belong to the same client and be linked to your partnership. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `client_account` | path | ya | integer | Client trading account number returned by the rebate client accounts list. |

**Request body:** Body (wajib) — application/json: object {rebate_percent: ['number', 'null'], destination_client_account: ['integer', 'null']}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/update-rebate-client](https://www.exness-api.com/reference/partnership/update-rebate-client)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Client settings updated. | — |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### GET `/v1/partnership/autorebates/groups` — Get rebate groups list

`operationId`: `listRebateGroups` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List rebate groups and their current percentage, period, linked code, client count, and active/default attributes. Use the group identifier to read its clients and rules. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `group_type` | query | tidak | array of string | Return only rebate groups of the specified types: `MANUAL` or `AUTO`. |
| `group_id` | query | tidak | array of integer | Return only rows belonging to the specified rebate groups. |
| `rebate_period` | query | tidak | array of string | Return only rebate groups using the specified calculation periods: `DAILY`, `WEEKLY`, or `MONTHLY`. |
| `link_code` | query | tidak | array of string | Return only rows attributed through the specified partner or referral-agent link codes. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: group_title, clients_count, created, rebate_percent, group_type, rebate_period, link_code |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-groups](https://www.exness-api.com/reference/partnership/list-rebate-groups)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, partner_uid: string, group_title: string, group_type: string, clients_count: ['integer', 'null'], rebate_percent: ['number', 'null'], created: string(date-time), is_default: boolean, rebate_size: object {min: number, max: number}, rebate_period: string, rebate_period_value: ['integer', 'null'], rebate_period_start: ['string', 'null'], rebate_period_end: ['string', 'null'], link_code: ['string', 'null']}, totals: object {count: integer, clients: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/autorebates/groups` — Create rebate group

`operationId`: `createRebateGroup` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Create a group to manage rebates for client trading accounts. A new group uses `MANUAL` and 0% by default. The group name must be unique among your rebate groups. The response returns the group ID and its settings. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: object {group_title: string, rebate_percent: number, group_type: string enum=[MANUAL, AUTO], is_default: boolean}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/create-rebate-group](https://www.exness-api.com/reference/partnership/create-rebate-group)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Group created. | `RebateGroup` {id: integer, partner_uid: string, group_title: string, group_type: string, clients_count: ['integer', 'null'], rebate_percent: ['number', 'null'], created: string(date-time), is_default: boolean, rebate_size: object {min: number, max: number}, rebate_period: string, rebate_period_value: ['integer', 'null'], rebate_period_start: ['string', 'null'], rebate_period_end: ['string', 'null'], link_code: ['string', 'null']} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### GET `/v1/partnership/autorebates/groups/{group_id}` — Get rebate group details

`operationId`: `getRebateGroup` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return one rebate group and its current configuration. The response includes the group type, rebate percentage or allowed range, schedule, linked code, and client count. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Rebate group identifier returned by the rebate group list. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-rebate-group](https://www.exness-api.com/reference/partnership/get-rebate-group)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {id: integer, partner_uid: string, group_title: string, group_type: string, clients_count: ['integer', 'null'], rebate_percent: ['number', 'null'], created: string(date-time), is_default: boolean, rebate_size: object {min: number, max: number}, rebate_period: string, rebate_period_value: ['integer', 'null'], rebate_period_start: ['string', 'null'], rebate_period_end: ['string', 'null'], link_code: ['string', 'null']} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### PATCH `/v1/partnership/autorebates/groups/{group_id}` — Update rebate group

`operationId`: `updateRebateGroup` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Update a group's name, rebate percentage, rebate period, default status, or partner link. Always include the intended `rebate_percent`, even when changing another setting. For `WEEKLY` or `MONTHLY`, send `rebate_period_value` with `rebate_period`: 1–7 for a weekday or 1–31 for a day of the month. A partner link code must belong to you and cannot be used by another group. Setting a positive percentage, making the group default, or changing its period switches it to `MANUAL`. Some changes need separate approval; check `need_approve` in the response. You cannot switch a group to `AUTO` or change an archived group with this operation. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Rebate group identifier returned by the rebate group list. |

**Request body:** Body (wajib) — application/json: object {group_title: string, rebate_percent: number, group_type: string enum=[MANUAL], is_default: boolean, rebate_period: string enum=[DAILY, WEEKLY, MONTHLY], rebate_period_value: ['integer', 'null'], link_code: ['string', 'null']}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/update-rebate-group](https://www.exness-api.com/reference/partnership/update-rebate-group)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Updated group and approval requirement. | `RebateGroupUpdate` {id: integer, partner_uid: string, group_title: string, group_type: string, clients_count: ['integer', 'null'], rebate_percent: ['number', 'null'], created: string(date-time), is_default: boolean, rebate_size: object {min: number, max: number}, rebate_period: string, rebate_period_value: ['integer', 'null'], rebate_period_start: ['string', 'null'], rebate_period_end: ['string', 'null'], link_code: ['string', 'null'], need_approve: boolean} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### DELETE `/v1/partnership/autorebates/groups/{group_id}` — Delete rebate group

`operationId`: `deleteRebateGroup` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Deactivate an empty rebate group. This operation does not remove its client accounts: remove them from the group first. If any accounts remain, the request returns HTTP 400 and the group stays active. When deletion succeeds, the group's rules are also deactivated. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Rebate group identifier returned by the rebate group list. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/delete-rebate-group](https://www.exness-api.com/reference/partnership/delete-rebate-group)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Group deleted. | object {status: string} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### GET `/v1/partnership/autorebates/groups/{group_id}/clients` — Get rebate group client accounts list

`operationId`: `listRebateGroupClients` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List the client trading accounts assigned to a rebate group. Rows include the effective rebate percentage, reward and processed-rebate amounts, destination account, and account attributes. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Return only rows belonging to the specified rebate groups. |
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `client_account_type` | query | tidak | array of string | Return only rows for the specified client trading account types. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `group_id` | query | tidak | array of integer | Filter by `group_id`. |
| `client_account` | query | tidak | array of string | Return only rows for the specified client trading account numbers. |
| `destination_client_account` | query | tidak | array of string | Return only rows for the specified rebate destination account numbers. |
| `client_uid` | query | tidak | array of string | Return only rows for the specified referred-client identifiers. |
| `date_from` | query | tidak | string(date) | Client registration date from, in YYYY-MM-DD format. |
| `date_to` | query | tidak | string(date) | Client registration date to, in YYYY-MM-DD format. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: partner_uid, group_title, group_type, clients_count, created, is_default, group_name, client_account_type, destination_client_account, partner_account, partner_code, client_account, client_uid, reg_date, rebate_percent, volume_lots, volume_usd, reward_usd, processed_rebate_usd, country, rebate_size |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-group-clients](https://www.exness-api.com/reference/partnership/list-rebate-group-clients)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, client_uid: ['string', 'null'], partner_account: string, client_account: string, group_id: ['integer', 'null'], volume_lots: ['number', 'null'], volume_usd: ['number', 'null'], reward: ['number', 'null'], reward_usd: ['number', 'null'], processed_rebate: number, processed_rebate_usd: number, rebate_percent: number, rebate_group_percent: ['integer', 'null'], group_title: ['string', 'null'], client_account_type: string, country: string, partner_currency: string, partner_code: ['string', 'null'], reg_date: string(date), destination_client_account: ['string', 'null'], rebate_size: ['object', 'null'] {min: number, max: number}}, totals: object {count: integer, group_title: ['string', 'null'], assign_clients_count: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/autorebates/groups/{group_id}/clients` — Add clients to rebate group

`operationId`: `addRebateGroupClients` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Add client trading accounts linked to your partnership to a rebate group. While an account belongs to the group, the group's rules determine its rebate percentage instead of its individual setting. The individual percentage resets to 0. Adding accounts to an `AUTO` group can switch it to `MANUAL`. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Rebate group identifier returned by the rebate group list. |

**Request body:** Body (wajib) — application/json: object {client_account: array of integer}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/add-rebate-group-clients](https://www.exness-api.com/reference/partnership/add-rebate-group-clients)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Client accounts added to the group. | — |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### DELETE `/v1/partnership/autorebates/groups/{group_id}/clients` — Remove clients from rebate group

`operationId`: `removeRebateGroupClients` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Remove client trading accounts from a rebate group. Every existing account in the request must belong to this group. If one belongs to another group or no group, the request returns HTTP 400 and no accounts are removed. Each removed account's individual rebate percentage resets to 0. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Rebate group identifier returned by the rebate group list. |

**Request body:** Body (wajib) — application/json: object {client_account: array of integer}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/remove-rebate-group-clients](https://www.exness-api.com/reference/partnership/remove-rebate-group-clients)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Client accounts removed from the group. | — |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### GET `/v1/partnership/autorebates/groups/{group_id}/rules` — Get rebate group rules

`operationId`: `listRebateGroupRules` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List the rules configured for a rebate group. Each rule describes its account types, reward-volume boundaries, rebate size, and evaluation priority. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Non-default active rules are evaluated in ascending `priority` order. The first rule whose account-type and reward-volume conditions match is applied. - If no non-default rule matches, the default rule is applied. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Rebate group identifier returned by the rebate group list. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-group-rules](https://www.exness-api.com/reference/partnership/list-rebate-group-rules)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {totals: object {count: integer}, data: array of object {id: integer, group_id: integer, name: string, is_default: boolean, is_active: boolean, priority: ['integer', 'null'], rebate_size: number, account_types: ['array', 'null'], min_reward_tv_usd: ['number', 'null'], max_reward_tv_usd: ['number', 'null'], min_reward_tv_lots: ['number', 'null'], max_reward_tv_lots: ['number', 'null'], created: string(date-time), updated: string(date-time)}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/autorebates/groups/{group_id}/rules` — Create rebate group rule

`operationId`: `createRebateGroupRule` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Add a rule that determines which rebate percentage applies to eligible client accounts. The new rule is active immediately at 0%, has no matching conditions, and comes after existing active rules. It can apply to accounts not matched by an earlier rule. Use the returned rule ID to set the intended percentage and qualifying account types or reward volumes with the update operation. If the group's active-rule limit has been reached, creation returns HTTP 400. Adding a rule to an `AUTO` group can switch it to `MANUAL`. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `group_id` | path | ya | integer | Rebate group identifier returned by the rebate group list. |

**Request body:** Body (wajib) — application/json: object {name: string}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/create-rebate-group-rule](https://www.exness-api.com/reference/partnership/create-rebate-group-rule)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Rule created. | `RebateRule` {id: integer, group_id: integer, name: string, is_default: boolean, is_active: boolean, priority: ['integer', 'null'], rebate_size: number, account_types: ['array', 'null'], min_reward_tv_usd: ['number', 'null'], max_reward_tv_usd: ['number', 'null'], min_reward_tv_lots: ['number', 'null'], max_reward_tv_lots: ['number', 'null'], created: string(date-time), updated: string(date-time)} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### PATCH `/v1/partnership/autorebates/groups/rules/{rule_id}` — Update rebate group rule

`operationId`: `updateRebateGroupRule` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Change a rule's name, rebate percentage, eligible account types, reward-volume conditions, or priority. Non-default rules run in ascending priority order; moving one rule adjusts the others. Use either USD or lot-based volume conditions, with a valid minimum-to-maximum range. You cannot add matching conditions to the default rule or change its priority. Changing a rule's percentage, account types, conditions, or priority can switch an `AUTO` group to `MANUAL`. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `rule_id` | path | ya | integer | Rebate rule identifier returned by the group rules list. |

**Request body:** Body (wajib) — application/json: object {name: string, rebate_size: number, account_types: array of string, min_reward_tv_usd: ['number', 'null'], max_reward_tv_usd: ['number', 'null'], min_reward_tv_lots: ['number', 'null'], max_reward_tv_lots: ['number', 'null'], priority: integer}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/update-rebate-group-rule](https://www.exness-api.com/reference/partnership/update-rebate-group-rule)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Updated rule. | `RebateRule` {id: integer, group_id: integer, name: string, is_default: boolean, is_active: boolean, priority: ['integer', 'null'], rebate_size: number, account_types: ['array', 'null'], min_reward_tv_usd: ['number', 'null'], max_reward_tv_usd: ['number', 'null'], min_reward_tv_lots: ['number', 'null'], max_reward_tv_lots: ['number', 'null'], created: string(date-time), updated: string(date-time)} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### DELETE `/v1/partnership/autorebates/groups/rules/{rule_id}` — Delete rebate group rule

`operationId`: `deleteRebateGroupRule` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Deactivate a rebate group rule. Later active rules move up in priority. Check the remaining rules afterward. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `rule_id` | path | ya | integer | Rebate rule identifier returned by the group rules list. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/delete-rebate-group-rule](https://www.exness-api.com/reference/partnership/delete-rebate-group-rule)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 204 | Rule deleted. | — |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### GET `/v1/partnership/autorebates/history` — Get rebate history

`operationId`: `listRebateHistory` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List rebate rows and their processing history. Use status, error, amount, source account, destination account, reward date, and processing date to reconcile individual client rebates. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` This is not a status-transition log.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: partner_account, client_account, volume_lots, reward, reward_usd, rebate, rebate_usd, rebate_percent, status, error_code, destination_client_account, group_id, group_title, processed_date, reward_date |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-history](https://www.exness-api.com/reference/partnership/list-rebate-history)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, partner_account: string, client_account: string, client_account_type: ['string', 'null'], rebate_group_title: ['string', 'null'], volume_lots: number, reward: number, reward_usd: number, rebate: number, rebate_usd: number, rebate_percent: number, status: string, error_code: ['string', 'null'], destination_client_account: ['string', 'null'], processed_date: ['string', 'null'](date), reward_date: string(date), group_id: ['integer', 'null']}, totals: object {id: ['integer', 'null'], date: ['string', 'null'](date), clients_count: integer, clients_approved_count: ['integer', 'null'], clients_rejected_count: ['integer', 'null'], reward_usd: number, topay_rebate_usd: number, status: ['string', 'null'], rejected_rebate_usd: ['number', 'null'], error_rebate_usd: ['number', 'null'], processed_rebate_usd: ['number', 'null'], group_id: ['integer', 'null'], group_name: ['string', 'null'], clients_pending_count: ['integer', 'null'], pending_reward_usd: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/autorebates/payments` — Get rebate payments list

`operationId`: `listRebatePayments` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List rebate-payment aggregates. Each payment summarizes its included rebate rows and shows the related accounts, reward and rebate amounts, status, processing date, and public payment error code when present. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: client_account, partner_account, reward, reward_usd, rebate, rebate_usd, status, error_code, destination_client_account, processed_date |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-payments](https://www.exness-api.com/reference/partnership/list-rebate-payments)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, partner_account: string, status: string, client_account: string, client_account_type: ['string', 'null'], destination_client_account: ['string', 'null'], reward: number, reward_usd: number, volume_lots: number, rebate: number, rebate_usd: number, processed_date: ['string', 'null'](date), error_code: ['string', 'null']}, totals: object {count: integer, reward: number, reward_usd: number, volume_lots: number, processed_rebate: number, processed_rebate_usd: number, rejected_rebate_usd: number, error_rebate_usd: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/autorebates/payments/{payment_id}/rebate-rows` — Get rebate payment rows

`operationId`: `listRebatePaymentRebateRows` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List the rebate rows included in one rebate payment. Use this breakdown to reconcile the payment total with its client-account calculations and processing results. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `payment_id` | path | ya | integer | Rebate-payment aggregate identifier returned by the rebate payments report. |
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: partner_account, client_account, volume_lots, reward, reward_usd, rebate, rebate_usd, rebate_percent, status, error_code, destination_client_account, group_id, group_title, processed_date, reward_date |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-payment-rebate-rows](https://www.exness-api.com/reference/partnership/list-rebate-payment-rebate-rows)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, partner_account: string, client_account: string, client_account_type: ['string', 'null'], rebate_group_title: ['string', 'null'], volume_lots: number, reward: number, reward_usd: number, rebate: number, rebate_usd: number, rebate_percent: number, status: string, error_code: ['string', 'null'], destination_client_account: ['string', 'null'], processed_date: ['string', 'null'](date), reward_date: string(date), group_id: ['integer', 'null']}, totals: object {status: ['string', 'null'], error_code: ['string', 'null'], partner_account: ['string', 'null'], client_account: ['string', 'null'], destination_client_account: ['string', 'null'], processed_date: ['string', 'null'](date), volume_lots: number, reward_usd: number, topay_rebate_usd: number, rejected_rebate_usd: number, error_rebate_usd: number, processed_rebate_usd: number, total_rebate_usd: number, clients_count: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/autorebates/{rebate_id}/aggregates` — Get grouped rebate batch totals

`operationId`: `listRebateAggregates` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Aggregate the rows of one generated rebate batch by client and account attributes. The response groups source row identifiers and totals their reward, volume, and rebate amounts for reconciliation. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `rebate_id` | path | ya | integer | Identifier of a rebate batch or calculation period returned by the rebate list or history report. |
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `client_account` | query | tidak | array of string | filter, client accounts |
| `status` | query | tidak | array of string | filter, status list of rebates rows |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: client_account, partner_account, reward, reward_usd, rebate, rebate_usd, status, destination_client_account, volume_lots, rebate_percent |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-aggregates](https://www.exness-api.com/reference/partnership/list-rebate-aggregates)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {rebate_rows_ids: array of integer, partner_account: string, client_account: string, client_account_type: ['string', 'null'], destination_client_account: ['string', 'null'], volume_lots: number, rebate_percent: number, reward: number, reward_usd: number, rebate: number, rebate_usd: number, status: string, error_code: ['string', 'null']}, totals: object {id: ['integer', 'null'], date: ['string', 'null'](date), clients_count: integer, clients_approved_count: ['integer', 'null'], clients_rejected_count: ['integer', 'null'], reward_usd: ['number', 'null'], topay_rebate_usd: ['number', 'null'], status: ['string', 'null'], rejected_rebate_usd: ['number', 'null'], error_rebate_usd: ['number', 'null'], processed_rebate_usd: ['number', 'null'], group_id: ['integer', 'null'], group_name: ['string', 'null'], clients_pending_count: ['integer', 'null'], pending_reward_usd: ['number', 'null']}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/autorebates/{rebate_id}/clients` — Get rebate batch account rows

`operationId`: `listRebateClientsByRebate` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List the client-account rebate rows belonging to one generated rebate batch. Rows expose calculation inputs, amounts, status, destination account, and processing error information. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The operation is safe to retry. For a missing or inaccessible resource, verify the identifier and the current resource list before retrying. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `rebate_id` | path | ya | integer | Identifier of a rebate batch or calculation period returned by the rebate list or history report. |
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `ordering` | query | tidak | string | Sort by one field. Prefix the field with - for descending order. Supported field names: partner_account, client_account, volume_lots, reward, reward_usd, rebate, rebate_usd, rebate_percent, status, error_code, destination_client_account, group_id, group_title, processed_date, reward_date |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-rebate-clients-by-rebate](https://www.exness-api.com/reference/partnership/list-rebate-clients-by-rebate)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, partner_account: string, client_account: string, client_account_type: ['string', 'null'], rebate_group_title: ['string', 'null'], volume_lots: number, reward: number, reward_usd: number, rebate: number, rebate_usd: number, rebate_percent: number, status: string, error_code: ['string', 'null'], destination_client_account: ['string', 'null'], processed_date: ['string', 'null'](date), reward_date: string(date), group_id: ['integer', 'null']}, totals: object {id: integer, date: string(date), clients_count: integer, clients_approved_count: integer, clients_rejected_count: integer, reward_usd: number, topay_rebate_usd: number, status: string, rejected_rebate_usd: number, error_rebate_usd: number, processed_rebate_usd: number, group_id: ['integer', 'null'], group_name: ['string', 'null'], clients_pending_count: integer, pending_reward_usd: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### PATCH `/v1/partnership/autorebates/{rebate_id}/clients` — Update rebate row destinations

`operationId`: `updateRebateRowDestinations` tags: `Rebates` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Choose another trading account of the same client to receive selected pending rebates instead of the default account. This choice also applies to future rebates earned on the original trading account. Identify one row with `rebate_row_id` or several with `rebate_row_ids`; rows in the same request must belong to the same client. The rows are changed one at a time. If one change fails, earlier rows may already have changed, so check each selected row afterward. Required scopes: - write: `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This API does not guarantee idempotent writes. If the response is lost, read the affected group, rule, client settings, or rebate rows before deciding whether to send the write again. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `rebate_id` | path | ya | integer | Generated rebate batch identifier returned by the batch list. |

**Request body:** Body (wajib) — application/json: object {rebate_row_id: integer, rebate_row_ids: array of integer, destination_client_account: integer} anyOf[; ]

**Halaman reference:** [https://www.exness-api.com/reference/partnership/update-rebate-row-destinations](https://www.exness-api.com/reference/partnership/update-rebate-row-destinations)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Rebate row destinations updated. | — |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |

#### GET `/v1/partnership/reports/clients` — Get clients report

`operationId`: `listReportClients` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return client-level partner reporting data, including registration, activity, reward, rebate, KYC, deposit, balance, and contact-sharing attributes. This report does not return a list of the client’s trading accounts; use the Client accounts report for account-level rows. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. - When `trade_fn_from` or `trade_fn_to` is used, the report returns only clients with a positive reward. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `client_uid` | query | tidak | array of string | Return only rows for the specified referred-client identifiers. |
| `short_client_uid` | query | tidak | array of string | Return only rows for the specified short client identifiers. |
| `client_country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `reg_date_from` | query | tidak | string(date) | Earliest client registration date to include. |
| `reg_date_to` | query | tidak | string(date) | Latest client registration date to include. |
| `trade_fn_from` | query | tidak | string(date) | Earliest client last-trade date to include. |
| `trade_fn_to` | query | tidak | string(date) | Latest client last-trade date to include. |
| `client_status` | query | tidak | array of string | Return clients matching one or more partner-attribution states. |
| `client_contact_sharing_status` | query | tidak | array of string | Return clients matching one or more contact-sharing states shown to the partner. |
| `contact_sharing_progress_status` | query | tidak | array of string | Return clients matching one or more identity-verification, first-deposit, or first-trade milestones. |
| `last_client_contact_sharing_dt_from` | query | tidak | string(date) | Earliest client contact-sharing date to include. |
| `last_client_contact_sharing_dt_to` | query | tidak | string(date) | Latest client contact-sharing date to include. |
| `ordering` | query | tidak | string | Comma-separated sort fields without spaces. Prefix a field with `-` for descending order; fields without the prefix use ascending order. Supported field names: partner_account, client_uid, reg_date, client_country, volume_mln_usd, reward_usd, trade_fn, client_status, rebate_amount_usd, last_client_contact_sharing_dt, client_balance, client_equity, deposit_amount, ftd_amount, last_week_failed_deposit_count |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-report-clients](https://www.exness-api.com/reference/partnership/list-report-clients)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {partner_account: string, client_uid: string, reg_date: string(date), client_country: string, volume_lots: number, volume_mln_usd: number, reward_usd: string, trade_fn: ['string', 'null'](date), client_contact_sharing_status: string, client_status: string, last_partner_contact_sharing_dt: ['string', 'null'](date-time), comment: ['string', 'null'], rebate_amount_usd: number, kyc_passed: boolean, ftd_received: boolean, ftt_made: boolean, last_client_contact_sharing_dt: ['string', 'null'](date-time), client_balance: integer, client_equity: integer, deposit_amount: integer, ftd_amount: integer, last_week_failed_deposit_count: integer}, totals: object {count: integer, volume_lots: number, volume_mln_usd: number, reward_usd: string, server_dt: ['string', 'null'](date-time), available_for_request: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/rewards` — Get reward history

`operationId`: `listRewardReports` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return first-level credited reward rows with client, account, link, volume, currency, and reward attributes. Use the filters and totals to reconcile partner rewards for a reporting period. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `aggregate_by` | query | ya | string enum=[year, quarter, month, week, day, hour, minute, second, raw] | Select the dimension used to aggregate the returned rows. |
| `client_account` | query | tidak | array of string | Return only rows for the specified client trading account numbers. |
| `client_account_type` | query | tidak | array of string | Return only rows for the specified client trading account types. |
| `client_uid` | query | tidak | array of string | Return only rows for the specified referred-client identifiers. |
| `country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `platform` | query | tidak | array of string | Return only rows for the specified client or acquisition platforms. |
| `currency` | query | tidak | string | Return only rows denominated in the specified currencies. |
| `link_code` | query | tidak | array of string | Return only rows attributed through the specified partner or referral-agent link codes. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `partner_account_name` | query | tidak | array of string | Return only rows whose partner-visible account name matches the supplied value. |
| `reward_date_from` | query | tidak | string(date) | Earliest partner reward date to include. |
| `reward_date_to` | query | tidak | string(date) | Latest partner reward date to include. |
| `subpartner_account` | query | tidak | array of string | Return only rows for the specified subpartner account numbers. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: client_account, client_account_type, client_uid, country, platform, currency, link_code, orders_count, partner_account, partner_account_name, reward, reward_date, reward_usd, subpartner_account, volume_lots, volume_mln_usd |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-reward-reports](https://www.exness-api.com/reference/partnership/list-reward-reports)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {client_account: ['string', 'null'], client_account_type: ['string', 'null'], client_uid: ['string', 'null'], country: ['string', 'null'], platform: ['string', 'null'], currency: string, link_code: ['string', 'null'], orders_count: integer, partner_account: string, partner_account_name: ['string', 'null'], reward: string, reward_date: string(date-time), reward_usd: string, subpartner_account: ['string', 'null'], volume_lots: number, volume_mln_usd: number}, totals: object {count: integer, volume_mln_usd: number, volume_lots: number, reward: string, reward_usd: string, orders_count: integer, currency: array of string}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/rewards/secondlevel` — Get second-level reward history

`operationId`: `listSecondLevelRewardReports` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return credited second-level reward rows attributed through subpartners. The report includes subpartner, client, account, volume, currency, and reward attributes for the selected period. Required scopes: - read: `partnership.all:read` or `partnership.all`. Runtime restrictions: - Second-level reward data is returned only when second-level rewards are available to the partner. Otherwise, the report can return an empty result set. Rules: - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `aggregate_by` | query | ya | string enum=[year, quarter, month, week, day, hour, minute, second, raw] | Select the dimension used to aggregate the returned rows. |
| `client_account` | query | tidak | array of string | Return only rows for the specified client trading account numbers. |
| `client_account_type` | query | tidak | array of string | Return only rows for the specified client trading account types. |
| `client_uid` | query | tidak | array of string | Return only rows for the specified referred-client identifiers. |
| `country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `platform` | query | tidak | array of string | Return only rows for the specified client or acquisition platforms. |
| `currency` | query | tidak | string | Return only rows denominated in the specified currencies. |
| `link_code` | query | tidak | array of string | Return only rows attributed through the specified partner or referral-agent link codes. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `partner_account_name` | query | tidak | array of string | Return only rows whose partner-visible account name matches the supplied value. |
| `reward_date_from` | query | tidak | string(date) | Earliest partner reward date to include. |
| `reward_date_to` | query | tidak | string(date) | Latest partner reward date to include. |
| `subpartner_account` | query | tidak | array of string | Return only rows for the specified subpartner account numbers. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: client_account, client_account_type, client_uid, country, platform, currency, link_code, orders_count, partner_account, partner_account_name, reward, reward_date, reward_usd, subpartner_account, volume_lots, volume_mln_usd |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-second-level-reward-reports](https://www.exness-api.com/reference/partnership/list-second-level-reward-reports)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {client_account: ['string', 'null'], client_account_type: ['string', 'null'], client_uid: ['string', 'null'], country: ['string', 'null'], platform: ['string', 'null'], currency: string, link_code: ['string', 'null'], orders_count: integer, partner_account: string, partner_account_name: ['string', 'null'], reward: string, reward_date: string(date-time), reward_usd: string, subpartner_account: ['string', 'null'], volume_lots: number, volume_mln_usd: number}, totals: object {count: integer, volume_mln_usd: number, volume_lots: number, reward: string, reward_usd: string, orders_count: integer, currency: array of string}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/clients/accounts` — Get client accounts report

`operationId`: `listReportClientAccounts` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return one row per referred client trading account, including the partner link code through which the client was attributed, account type, platform, activity dates, volume, reward, and partner comment. Use this endpoint when account-level detail is required. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=10 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `partner_account_name` | query | tidak | array of string | Return only rows whose partner-visible account name matches the supplied value. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `partner_code` | query | tidak | array of string | Return only rows attributed through the specified partner link codes. |
| `client_country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `platform` | query | tidak | array of string | Return only rows for the specified client or acquisition platforms. |
| `client_uid` | query | tidak | array of string | Return only rows for the specified short referred-client identifiers. |
| `client_account` | query | tidak | array of string | Return only rows for the specified client trading account numbers. |
| `client_account_type` | query | tidak | array of string | Return only rows for the specified client trading account types. |
| `client_account_created_from` | query | tidak | string(date) | Earliest client trading-account creation date to include. |
| `client_account_created_to` | query | tidak | string(date) | Latest client trading-account creation date to include. |
| `client_account_last_trade_from` | query | tidak | string(date) | Earliest last-trade date to include for a client trading account. |
| `client_account_last_trade_to` | query | tidak | string(date) | Latest last-trade date to include for a client trading account. |
| `comment` | query | tidak | string | Return only rows whose saved partner comment contains the supplied text. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: partner_account_name, partner_account, partner_code, client_uid, client_country, platform, client_account, client_account_type, client_account_created, client_account_last_trade, volume_lots, volume_mln_usd, reward, reward_usd, comment |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-report-client-accounts](https://www.exness-api.com/reference/partnership/list-report-client-accounts)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, partner_account: string, partner_account_name: string, partner_account_currency: string, partner_code: ['string', 'null'], client_uid: ['string', 'null'], client_account: string, client_account_type: ['string', 'null'], client_country: string, platform: ['string', 'null'], client_account_created: string(date), client_account_last_trade: ['string', 'null'](date), volume_lots: string, volume_mln_usd: string, reward: string, reward_usd: string, comment: ['string', 'null']}, totals: object {count: integer, clients_count: integer, volume_mln_usd: string, volume_lots: string, reward: string, reward_usd: string, partner_account_currency: array of string}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/clients/accounts/second-level` — Get second-level client accounts report

`operationId`: `listSecondLevelReportClientAccounts` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return client trading accounts attributed through subpartners, including subpartner, client, platform, activity, volume, reward, and comment fields. Use it to analyze second-level account activity. Required scopes: - read: `partnership.all:read` or `partnership.all`. Runtime restrictions: - Second-level client-account data is returned only when second-level rewards are available to the partner. Otherwise, the report can return an empty result set. Rules: - Returned `client_account` values are masked and cannot be used as trading-account identifiers in another operation. - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=10 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `partner_account_name` | query | tidak | array of string | Return only rows whose partner-visible account name matches the supplied value. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `subpartner_uid` | query | tidak | array of string | Return only rows for the specified subpartner identifiers. |
| `subpartner_account` | query | tidak | array of string | Return only rows for the specified subpartner account numbers. |
| `client_uid` | query | tidak | array of string | Return only rows for the specified referred-client identifiers. |
| `client_country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `platform` | query | tidak | array of string | Return only rows for the specified client or acquisition platforms. |
| `client_account_created_from` | query | tidak | string(date) | Earliest client trading-account creation date to include. |
| `client_account_created_to` | query | tidak | string(date) | Latest client trading-account creation date to include. |
| `client_account_last_trade_from` | query | tidak | string(date) | Earliest last-trade date to include for a client trading account. |
| `client_account_last_trade_to` | query | tidak | string(date) | Latest last-trade date to include for a client trading account. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: partner_account_name, partner_account, subpartner_uid, subpartner_account, client_uid, client_country, platform, client_account, client_account_last_trade, client_account_created, volume_lots, volume_mln_usd, reward, reward_usd, comment |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-second-level-report-client-accounts](https://www.exness-api.com/reference/partnership/list-second-level-report-client-accounts)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, partner_account: string, partner_account_name: string, partner_account_currency: string, subpartner_uid: ['string', 'null'], subpartner_account: ['string', 'null'], client_uid: ['string', 'null'], client_account: ['string', 'null'], client_country: string, platform: ['string', 'null'], client_account_created: string(date), client_account_last_trade: ['string', 'null'](date), volume_lots: string, volume_mln_usd: string, reward: string, reward_usd: string, comment: ['string', 'null']}, totals: object {count: integer, clients_count: integer, volume_mln_usd: string, volume_lots: string, reward: string, reward_usd: string, partner_account_currency: array of string}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### POST `/v1/partnership/reports/clients/comment` — Set client account comment

`operationId`: `createReportClientComment` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Create or replace the partner comment associated with a client trading account and comment type. After an unknown write outcome, read the Client accounts report before retrying. Required scopes: - write: `partnership.all`. Runtime restrictions: - The `partner_account` and `client_account` pair must identify a client-account record visible to the partner associated with the API key. Otherwise, the operation returns `NotFound`. Rules: - `comment` can contain up to 700 characters. An empty string replaces the current comment with an empty value. - `comment_type` must be `CLIENT` or `SUBPARTNER`; when omitted, it defaults to `CLIENT`. - A comment is unique for the `partner_account`, `client_account`, and `comment_type` combination. A subsequent request for the same combination replaces the existing comment. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - The current Partnership API does not provide idempotent-write semantics. After a timeout or connection failure, read the affected resource or list before deciding whether to retry. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: object {partner_account: string, client_account: string, comment: string, comment_type: string enum=[CLIENT, SUBPARTNER] default='CLIENT'}

**Halaman reference:** [https://www.exness-api.com/reference/partnership/create-report-client-comment](https://www.exness-api.com/reference/partnership/create-report-client-comment)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {status: string enum=[OK]} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/clients/registrations/byday` — Get daily client registration counts

`operationId`: `listDailyClientRegistrations` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return referred-client registration counts grouped by day for the requested date range. Use totals for the complete period rather than deriving totals from individual pages. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - The period from `reg_date_from` to `reg_date_to` must not exceed 366 days. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `reg_date_from` | query | ya | string(date) | Earliest registration date to include. |
| `reg_date_to` | query | ya | string(date) | Latest registration date to include. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-daily-client-registrations](https://www.exness-api.com/reference/partnership/list-daily-client-registrations)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {amount: integer, reg_date: string(date)}, totals: object {amount: integer}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/clients/subpartners` — Get subpartners report

`operationId`: `listSubpartnerReports` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return subpartner rows with registration, status, account, referred-client count, second-level volume, reward activity, and comments. Use it to monitor the master partner’s second-level network. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `partner_account` | query | tidak | array of string | Return only rows for the specified partner account numbers. |
| `partner_account_name` | query | tidak | array of string | Return only rows whose partner-visible account name matches the supplied value. |
| `reg_date` | query | tidak | string(date) | Return only rows for the specified registration date. |
| `reg_date_from` | query | tidak | string(date) | Earliest registration date to include. |
| `reg_date_to` | query | tidak | string(date) | Latest registration date to include. |
| `last_subclient_reward_dt_from` | query | tidak | string(date) | filter, last subclient reward date from |
| `last_subclient_reward_dt_to` | query | tidak | string(date) | filter, last subclient reward date to |
| `subpartner_uid` | query | tidak | array of string | Return only rows for the specified subpartner identifiers. |
| `subpartner_account` | query | tidak | array of string | Return only rows for the specified subpartner account numbers. |
| `subpartner_status` | query | tidak | array of string | Return only subpartners in the specified statuses. |
| `comment` | query | tidak | string | Return only rows whose saved partner comment contains the supplied text. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: partner_account, partner_account_name, subpartner_account, reg_date, subclients_count, subclients_volume_lots, subclients_volume_mln_usd, subclient_commission_usd, pk, comment, last_subclient_reward_dt, subpartner_uid, subpartner_tier |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-subpartner-reports](https://www.exness-api.com/reference/partnership/list-subpartner-reports)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {partner_account: string, reg_date: string(date), subclients_count: integer, subclients_volume_lots: number, subclients_volume_mln_usd: number, last_subclient_reward_dt: ['string', 'null'](date-time), partner_account_name: ['string', 'null'], subpartner_uid: string, subpartner_account: string, subpartner_tier: string, subpartner_tier_order: integer, subclient_commission_usd: number, comment: ['string', 'null']}, totals: object {count_subpartners: integer, count_subpartners_account: integer, subclients_count: ['integer', 'null'], subclients_volume_lots: ['number', 'null'], subclients_volume_mln_usd: ['number', 'null']}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/conversion` — Get performance statistics (conversion)

`operationId`: `listConversionReports` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Analyze how referred clients progress from a link click through registration, deposit, trading, and reward. Group the funnel by one dimension, such as date, campaign, link, country, or referrer, then use filters to narrow the selected population. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - When `group_by` is `day`, both `date_from` and `date_to` are required and the period must not exceed 180 days. - `ordering` is required. Supply at least one supported sort field, for example `-day` when `group_by=day`. A missing or empty value returns HTTP 400. - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `date_from` | query | tidak | string(date) | Start date of the report period. |
| `date_to` | query | tidak | string(date) | End date of the report period. |
| `country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `campaign_code` | query | tidak | array of string | Return only rows associated with the specified campaign identifiers. |
| `campaign_title` | query | tidak | string | Return only rows associated with the specified campaign title. |
| `tags` | query | tidak | array of string | Filter by tags. Repeat the parameter for multiple tags, for example tags=spring&tags=email. |
| `referrer_domain` | query | tidak | string | Return only rows attributed to the specified referring domain. |
| `group_by` | query | ya | string enum=[day, week, month, year, country, link, campaign, referrer, referrer_domain] | Single dimension used to group the conversion rows. |
| `ordering` | query | ya | string | Required sort specification for this report. Provide at least one field as a comma-separated list without spaces. Supported field names: day, week, month, year, impression_count, deposit_usd, roi, click_count, volume_mln_usd, volume_lots, epc, spend, cpr, cpc, trade_starting_count, deposit_count, ctr, reward_usd, conversion, campaign_created, registration_count, link, country, click_url, campaign_code, referrer, referrer_domain |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-conversion-reports](https://www.exness-api.com/reference/partnership/list-conversion-reports)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {group_fields: array of object}, totals: object {count: integer, click_count: integer, registration_count: integer, deposit_count: integer, deposit_usd: integer, trade_starting_count: integer, volume_mln_usd: number, reward_usd: number, volume_lots: number, conversion: number, impression_count: integer, spend: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/conversion/campaign/{campaign_code}` — Get performance statistics (campaign)

`operationId`: `getCampaignConversionReport` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return acquisition and conversion performance for one campaign. Use the campaign code from the Campaigns API and optional date, country, tag, and referrer filters to narrow the result. Required scopes: - read: `partnership.all:read` or `partnership.all`. Runtime restrictions: - Metrics are evaluated in the partner context associated with the API key and restricted to the `campaign_code` in the path. If no matching conversion events exist, the report returns an empty result set. Rules: - The campaign is selected only by the required `campaign_code` path parameter. - You can provide at most four `tags`. Each tag must contain one to 16 letters, digits, or underscores. - `campaign_title`, when supplied, can contain up to 100 characters. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `campaign_code` | path | ya | string | Stable campaign identifier returned by the campaign list and used to restrict the campaign-specific Performance statistics report to that campaign. |
| `date_from` | query | tidak | string(date) | Start date of the report period. |
| `date_to` | query | tidak | string(date) | End date of the report period. |
| `country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `campaign_title` | query | tidak | string | Return only rows associated with the specified campaign title. |
| `tags` | query | tidak | array of string | Filter by tags. Repeat the parameter for multiple tags, for example tags=spring&tags=email. |
| `referrer_domain` | query | tidak | string | Return only rows attributed to the specified referring domain. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-campaign-conversion-report](https://www.exness-api.com/reference/partnership/get-campaign-conversion-report)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {click_count: integer, registration_count: integer, deposit_count: integer, deposit_usd: integer, trade_starting_count: integer, volume_mln_usd: number, reward_usd: number, volume_lots: number, conversion: number, impression_count: integer, spend: number, ctr: number, roi: number, cpc: number, cpr: number, epc: number, partner_link: string, campaign: string}, totals: object {count: integer, click_count: integer, registration_count: integer, deposit_count: integer, deposit_usd: integer, trade_starting_count: integer, volume_mln_usd: number, reward_usd: number, volume_lots: number, conversion: number, impression_count: integer, spend: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/ib/performance` — Get performance statistics (IB)

`operationId`: `getIbPerformanceReport` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return IB acquisition and trading performance grouped by one or two requested dimensions, such as date and campaign. The report combines link activity, registrations, trading volume, clients, and reward-related measures for revenue-share analysis. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Provide no more than two `group_by` dimensions. - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `group_by` | query | ya | array of string enum=[day, week, month, year, country, campaign_title, partner_code, referrer_domain, track1, track2, track3, track4, track5, utm_source, utm_medium, utm_campaign, utm_term, utm_content] | One or two grouping dimensions. Possible values: day, week, month, year, country, campaign_title, partner_code, referrer_domain, track1, track2, track3, track4, track5, utm_source, utm_medium, utm_campaign, utm_term, utm_content |
| `link_clicked_from` | query | tidak | string(date) | Earliest partner-link click date to include. |
| `link_clicked_to` | query | tidak | string(date) | Latest partner-link click date to include. |
| `country` | query | tidak | array of string | Return only rows associated with the specified client countries. |
| `partner_code` | query | tidak | array of string | Return only rows attributed through the specified partner link codes. |
| `campaign_title` | query | tidak | array of string | Return only rows associated with the specified campaign title. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: day, week, month, year, country, campaign_title, partner_code, referrer_domain, track1, track2, track3, track4, track5, utm_source, utm_medium, utm_campaign, utm_term, utm_content, click_count, registration_count, kyc_passed, first_deposit_count, trade_starting_trial_count, trade_starting_real_count, volume_mln_usd, reward_usd, volume_lots |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-ib-performance-report](https://www.exness-api.com/reference/partnership/get-ib-performance-report)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {group_fields: array of object, click_count: integer, registration_count: integer, kyc_passed: integer, first_deposit_count: integer, trade_starting_trial_count: integer, trade_starting_real_count: integer, volume_mln_usd: number, volume_lots: number, reward_usd: number}, totals: object {count: integer, click_count: integer, registration_count: integer, kyc_passed: integer, first_deposit_count: integer, deposit_usd: integer, trade_starting_real_count: integer, trade_starting_trial_count: integer, volume_mln_usd: number, volume_lots: number, reward_usd: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/orders` — Get client transactions

`operationId`: `listOrderReports` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return closed client-order rows used in partner reward reporting for the requested reward-date range. The `order_id` filter accepts only the numeric order number, while each response row returns `order_id` as `<server_code>:<order_number>`; extract the part after `:` before filtering by a returned value. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. - `date_to` must be no more than 32 days after `date_from`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `client_account` | query | tidak | array of string | filter, client account number |
| `date_from` | query | ya | string(date) | filter, reward date from |
| `date_to` | query | ya | string(date) | filter, reward date to |
| `order_id` | query | tidak | integer | Raw numeric trading order number to filter by. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: symbol, open_spread, volume_lots, volume_mln_usd, date, close_date, open_date, client_account, reward, reward_usd |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-order-reports](https://www.exness-api.com/reference/partnership/list-order-reports)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {symbol: string, formula_code: string, volume_lots: number, volume_mln_usd: number, reward_usd: number, reward: number, currency: string, open_spread: ['number', 'null'], close_spread: ['number', 'null'], open_date: ['string', 'null'](date-time), close_date: string(date-time), client_account_type: string, avg_spread: ['number', 'null'], date: string(date), partner_account: string, client_account: string, order_id: string}, totals: object {client_account_type: array of string, count: integer, reward_usd: number, volume_lots: number, volume_mln_usd: number, currency: array of string}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/orders/pending` — Get transactions pending payment

`operationId`: `listPendingOrderReports` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return aggregated client orders that are still pending reward processing, grouped by client account and account type. Counts and volume totals describe pending report input, not credited reward. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rules: - The report includes pending orders created since the start of the current UTC day. - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `limit` | query | tidak | integer default=100 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `client_account` | query | tidak | array of string | Return only rows for the specified client trading account numbers. |
| `ordering` | query | tidak | string | ordering, Comma-separated list without spaces. Supported field names: client_account, count_orders, volume_lots, volume_mln_usd |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-pending-order-reports](https://www.exness-api.com/reference/partnership/list-pending-order-reports)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {client_account: string, client_account_type: string, count_orders: integer, volume_lots: number, volume_mln_usd: number, currency: string}, totals: object {count: integer, count_orders: integer, volume_lots: number, volume_mln_usd: number}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/progress-reward` — Get progress rewards list

`operationId`: `listProgressRewardReports` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

List progress-reward compensation records, including the qualification period, tier movement, compensation amount, and commission percentages by account category. Use the compensation identifier to request its order-level calculation details. Required scopes: - read: `partnership.all:read` or `partnership.all`. Runtime restrictions: - The partner associated with the API key must be known to the progress-reward service. Otherwise, the operation returns `NotFound`. Rules: - The response includes compensation records with a recorded payment status update, including rejected payments. The presence of a record or payment_date does not confirm a successful payout. - Records are returned in descending payment-date order. This operation does not support pagination or filters. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Halaman reference:** [https://www.exness-api.com/reference/partnership/list-progress-reward-reports](https://www.exness-api.com/reference/partnership/list-progress-reward-reports)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {compensation_id: integer, payment_date: string(date-time), compensation_period_start: string(date-time), compensation_period_end: string(date-time), old_tier_group_id: integer, new_tier_group_id: integer, compensation_amount: number, commission_percentage: object}, totals: object {count: integer, ab_test_enabled: boolean}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/reports/progress-reward/{compensation_id}/detailed` — Get progress reward calculation details

`operationId`: `getProgressRewardDetails` tags: `Reports` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return order-level calculation rows for one progress-reward compensation record. Rows show the original and adjusted reward rates and the resulting progress-reward amount. Required scopes: - read: `partnership.all:read` or `partnership.all`. Runtime restrictions: - `compensation_id` must have reward-order rows associated with the partner represented by the API key. Otherwise, the operation returns `NotFound`. Rules: - Use `limit` and `offset` together to paginate the result set. - Keep the same filter set and ordering while retrieving additional pages. - Only one sort field is applied. Supported fields are `progress_reward_amount_usd` and `reward_date`; prefix the field with `-` for descending order. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - This read operation can be retried. Results may change as report data is updated. Keep the same filters and ordering when reading additional pages, where pagination is supported. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError` - `NotFound`

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `compensation_id` | path | ya | integer | Progress-reward compensation identifier returned by the progress reward report. |
| `limit` | query | tidak | integer default=20 | Maximum number of items to return. |
| `offset` | query | tidak | integer default=0 | Number of items to skip before returning results. |
| `ordering` | query | tidak | string | Optional single sort field: progress_reward_amount_usd or reward_date. Prefix the field with - for descending order. |

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-progress-reward-details](https://www.exness-api.com/reference/partnership/get-progress-reward-details)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | object {data: array of object {id: integer, client_account: string, reward_date: string(date-time), account_type: string, order_id: integer, progress_reward_amount_usd: number, initial_reward_usd: number, initial_reward_size: number, old_reward_size: number, new_reward_size: number}, totals: object {count: integer, progress_reward_amount_usd: number, progress_reward_period_start: string(date-time), progress_reward_period_end: string(date-time)}} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 404 | Requested resource was not found or is not visible to the authenticated partner. | `NotFoundErrorResponse` {code: string enum=[NotFound], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

#### GET `/v1/partnership/partner/summary` — Get partner summary

`operationId`: `getPartnerSummary` tags: `Partner` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth.

Return the partner profile summary, including identity, entity, country, accounts, reward and equity totals, client count, permissions, reward schemas, and default link. Use it as the starting point for partner-level integrations. Required scopes: - read: `partnership.all:read` or `partnership.all`. Rate limits: - This operation counts toward the shared limit of **600 requests per 60 seconds per partner**, across all of the partner's API keys and all Partnership API operations. Consistency and recovery notes: - For temporary errors, retry the request with backoff and fresh authentication headers. Honor `Retry-After` when returned. For authentication or access errors, correct the cause before retrying. See [Troubleshooting](/partnership/guides/troubleshooting) for code-specific actions. Possible errors: - `Throttled` - `ServiceTransportError` - `Error` - `AuthenticationFailed` - `PermissionDenied` - `ValidationError`

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Halaman reference:** [https://www.exness-api.com/reference/partnership/get-partner-summary](https://www.exness-api.com/reference/partnership/get-partner-summary)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Successful response. | `PartnerSummary` {uid: string(uuid), entity_id: string(uuid), entity: ['string', 'null'], name: string, country: string, summary_reward:  oneOf[`Money` {amount:  allOf[`DecimalString`], currency: string}; null], cpa_reward_pending: `Money` {amount:  allOf[`DecimalString`], currency: string}, cpa_reward_rejected: `Money` {amount:  allOf[`DecimalString`], currency: string}, clients_count: integer, summary_equity: `Money` {amount:  allOf[`DecimalString`], currency: string}, accounts: array of `PartnerAccount` {account: string, account_type: string, account_platform: string, equity: `Money` {amount:  allOf[`DecimalString`], currency: string}, archived: boolean, is_hidden: boolean, created: string(date-time)}, reg_date: string(date-time), permissions: object, has_shared_report: boolean, fake_email: ['string', 'null'], is_blocked: boolean, reward_schemas: array of string, default_link: string, kyc_grace_period_status: ['string', 'null']} |
| 400 | Bad request or validation error. The response uses either the numeric request-processing error response or the Partnership string-code error response. | `BadRequestErrorResponse` |
| 401 | Authentication failed. Authentication processing errors use numeric codes; a Partnership operation authentication error uses a string code. | `AuthorizationFailedErrorResponse` |
| 403 | Operation is not permitted for the authenticated API key, partner, or operation scope. | `ForbiddenErrorResponse` |
| 429 | Rate limit exceeded. | `TooManyRequestsErrorResponse` |
| 504 | A service required by the Partnership operation could not be reached or timed out. | `GatewayTimeoutErrorResponse` {code: string enum=[ServiceTransportError], message: string, details:  oneOf[array of `ErrorDetail` {field: string, code: string, message: string}; object; string]} |
| 500 | The API or a service required by the operation could not complete the request. | `InternalServerErrorResponse` |
| 502 | The API could not complete the request to the Partnership service. | `BadGatewayErrorResponse` {code: integer enum=[1], error_message: string enum=[SYSTEM_BAD_GATEWAY], retry_after: string(date-time), description: string} |
| 503 | A required service is temporarily unavailable or the request deadline was exceeded. | `ServiceUnavailableErrorResponse` {code: integer enum=[2], error_message: string enum=[SYSTEM_TEMPORARY_UNAVAILABLE], retry_after: string(date-time), description: string} |

## 7. Payments — Exness Payments API v1.0.0

File kontrak: [payments.public.yaml](https://www.exness-api.com/openapi/payments.public.yaml)

**Servers:** `/` (The API host is provided during onboarding, together with your API credentials. All paths are relative to that host.)

**Tags:** `Transfers`, `Accounts`

### Aturan khusus Payments

- Transfer adalah pemindahan dana antar akun Exness: ke akun sendiri (`destination_type: own_account`) atau ke klien lain (`destination_type: another_client`). Setiap transfer punya `transfer_id`; statusnya bisa dibaca pengirim **dan** penerima bila scope key mencakup tipe transfer itu. Transfer tidak dapat dibatalkan/dibalik lewat API. [4]
- **Scope:** “Internal transfers” mencakup `own_account`, saldo, dan status; “Partner transfers” mencakup transfer dari Partner Reward Wallet ke klien lain, saldo, dan status. Request di luar scope ditolak `AUTH_PERMISSION_DENIED`; transfer yang tipenya di luar scope key dilaporkan `TRANSFER_NOT_FOUND`. [4]
- Jendela waktu timestamp mengikuti kredensial yang diberikan. [4]

### 7.1 Tabel semua operasi (3 operasi)

| # | Method | Path | `operationId` | Ringkasan | Halaman reference |
|---:|---|---|---|---|---|
| 1 | POST | `/v1/transfers` | `createTransfer` | Create a transfer | [ref](https://www.exness-api.com/reference/payments/create-transfer) |
| 2 | GET | `/v1/accounts/{account_id}/balance` | `getAccountBalance` | Get account balance | [ref](https://www.exness-api.com/reference/payments/get-account-balance) |
| 3 | GET | `/v1/transfers/{transfer_id}` | `getTransfer` | Get a transfer | [ref](https://www.exness-api.com/reference/payments/get-transfer) |

### 7.2 Detail tiap operasi

#### POST `/v1/transfers` — Create a transfer

`operationId`: `createTransfer` tags: `Transfers` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Creates a transfer from one of your accounts to the destination you choose with `destination_type`: - `own_account` — another of your own accounts - `another_client` — an account of another Exness client; available to partners whose API key has the `Partner transfers` scope, and the money is always sent from your Partner Reward Wallet Provide only the accounts and the amount, in the currency of the source account. You do not need to specify the currency, payment method, or conversion details — the service determines them from the accounts. `destination_type` must match the destination account: if you pass `own_account` with an account that is not yours, or `another_client` with your own account, the API responds with `ACCOUNT_NOT_FOUND` — the same answer as for an account that does not exist. The request is processed synchronously: the response contains either the created transfer — its `transfer_id` plus the transfer amount in the source account currency (`source`) and in the destination account currency (`destination`) — or an error. A created transfer can still be in the `processing` status; check its final status with `GET /v1/transfers/{transfer_id}`. A created transfer cannot be cancelled or reversed through the API. Check the destination account before sending. If a transfer was sent to a wrong account, contact Customer Support. The operation is idempotent. Reuse the same `EXN-IDEMPOTENCY-KEY` when retrying the same request. Recovery rules: - after `TRANSFER_OUTCOME_UNKNOWN`, `SYSTEM_INTERNAL_ERROR`, `SYSTEM_TEMPORARY_UNAVAILABLE`, a non-API response, or no response, the outcome is unknown: resend the same request with the same idempotency key. A `201` returns the existing transfer without executing it again, or the transfer created by the retry - before each request, record durably that it is being sent; if your system stops before it records the answer, the outcome is unknown - after `AUTH_INVALID_API_KEY`, `AUTH_INVALID_SIGNATURE`, `AUTH_PERMISSION_DENIED`, or `REQUEST_RATE_LIMIT` on a retry, fix the cause and resend the same request with the same key - any other error on a retry leaves the outcome unknown, because the source account, funds, limits, and eligibility are checked before the key is looked up. Do not change the request or the key - if you stop resending without a `201`, retire the key first: record durably that it is never sent again. Then check Transaction History, and use a new key only after Customer Support confirms that no transfer was created - `TRANSFER_OUTCOME_UNKNOWN` and lost responses do not return a `transfer_id`; `GET /v1/transfers/{transfer_id}` shows the status of a transfer whose `transfer_id` you received in a `201` response - to try again after a transfer is `rejected`, send a new request with a new idempotency key; the old key stays bound to the rejected transfer - transfers are also visible in Transaction History in the Payments & wallet section of your Personal Area Possible public error codes: - `REQUEST_INVALID` (400) - `AUTH_INVALID_API_KEY`, `AUTH_INVALID_SIGNATURE` (401) - `AUTH_PERMISSION_DENIED` (403), including a `destination_type` not covered by the scopes of your API key - `TRANSFER_SOURCE_NOT_ALLOWED` (403, `destination_type: another_client` only) - `ACCOUNT_NOT_FOUND` (404) - `REQUEST_IDEMPOTENCY_KEY_REUSED`, `TRANSFER_INSUFFICIENT_FUNDS` (409) - `REQUEST_INVALID_PARAMETERS`, `TRANSFER_NOT_SUPPORTED`, `TRANSFER_DESTINATION_NOT_SUPPORTED`, `OPERATION_NOT_ALLOWED`, `TRANSFER_AMOUNT_TOO_SMALL`, `TRANSFER_AMOUNT_TOO_LARGE`, `TRANSFER_LIMIT_REACHED`, `TRANSFER_MT_ACCOUNT_NOT_SUPPORTED` (422) - `REQUEST_RATE_LIMIT` (429) - `SYSTEM_INTERNAL_ERROR`, `TRANSFER_OUTCOME_UNKNOWN` (500) - `SYSTEM_TEMPORARY_UNAVAILABLE` (503)

**Parameter:** tidak ada (selain header `EXN-*` §2).

**Request body:** Body (wajib) — application/json: `TransferRequest` {destination_type: `TransferDestinationType` enum=[own_account, another_client], source_account: `AccountId`, destination_account: `AccountId`, amount: `Amount`}

**Halaman reference:** [https://www.exness-api.com/reference/payments/create-transfer](https://www.exness-api.com/reference/payments/create-transfer)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 201 | Transfer created. The transfer can still be `processing`; get its final status (`done` or `rejected`) with `GET /v1/transfers/{transfer_id}`. | `TransferCreated` {transfer_id: `TransferId`, source: `Money` {amount: string, currency: string}, destination: `Money` {amount: string, currency: string}} |
| 400 | Request is malformed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 401 | Authentication failed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 403 | The API key is not allowed to perform this operation (scope or source IP), or the source account is not allowed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 404 | The source or destination account does not exist, is not available to your API key, or does not match the declared `destination_type`. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 409 | The idempotency key was reused with a different request, or the source account lacks funds. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 422 | Request parameters or transfer rules validation failed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 500 | Unexpected internal error, or the transfer outcome is unknown. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 503 | Service temporarily unavailable. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |

#### GET `/v1/accounts/{account_id}/balance` — Get account balance

`operationId`: `getAccountBalance` tags: `Accounts` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns the balance of one of the accounts available to your API key: the amount available for transfers from this account. The signed `EXN-IDEMPOTENCY-KEY` header is required with an empty value for this GET request.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `account_id` | path | ya | `AccountId` | The account to read. Must be available to your API key. |

**Halaman reference:** [https://www.exness-api.com/reference/payments/get-account-balance](https://www.exness-api.com/reference/payments/get-account-balance)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Account balance available for transfers. | `AccountBalance` {account_id: `AccountId`, balance: string, currency: string} |
| 400 | Request is malformed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 401 | Authentication failed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 403 | The API key is not allowed to perform this operation (scope or source IP). | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 404 | The account does not exist or is not available to your API key. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 422 | Request parameters did not pass validation. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 500 | Unexpected internal error. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 503 | Service temporarily unavailable. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |

#### GET `/v1/transfers/{transfer_id}` — Get a transfer

`operationId`: `getTransfer` tags: `Transfers` security schemes: ExnApiKeyAuth, ExnTimestampAuth, ExnDataAuth, ExnSignatureAuth, ExnSignVersionAuth, ExnIdempotencyKeyAuth.

Returns the current status of a transfer. Use it with the `transfer_id` returned in the `201` response of `POST /v1/transfers` to learn whether the transfer is `done` or `rejected`. The response contains the transfer status only. For the details of a transfer that is not `done`, see Transaction History in the Payments & wallet section of your Personal Area. The signed `EXN-IDEMPOTENCY-KEY` header is required with an empty value for this GET request. The transfer is readable by its sender and its recipient: by any of their API keys whose scopes cover the transfer type, including keys created after the transfer. A transfer that is not visible to your API key is reported as `TRANSFER_NOT_FOUND`.

**Parameter:**

| Nama | `in` | Wajib | Tipe / enum / default | Keterangan |
|---|---|---|---|---|
| `transfer_id` | path | ya | `TransferId` | Transfer identifier returned when the transfer was created. |

**Halaman reference:** [https://www.exness-api.com/reference/payments/get-transfer](https://www.exness-api.com/reference/payments/get-transfer)

**Response:**

| HTTP | Deskripsi | Skema response |
|---|---|---|
| 200 | Current transfer status. | `Transfer` {transfer_id: `TransferId`, status: string enum=[processing, done, rejected]} |
| 400 | Request is malformed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 401 | Authentication failed. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 403 | The API key is not allowed to perform this operation (scope or source IP). | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 404 | The transfer does not exist, you are neither its sender nor its recipient, or its type is not covered by the scopes of your API key. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 422 | Request parameters did not pass validation. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 429 | Public API endpoint quota exceeded. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 500 | Unexpected internal error. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |
| 503 | Service temporarily unavailable. | `ErrorResponse` {code: `PublicApiErrorCode` enum=[2, 3, 1000, 1001, 1002, 2000, 3000, 3001, 3015, 3016, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009, 7010], error_message: string, description: string} |

## 8. Trading Contract (Spesifikasi Instrumen): Bentuk Kontrak dan Batasannya

Situs ini **tidak** menerbitkan daftar simbol trading sebagai halaman statis. Yang diterbitkan adalah *bentuk* kontraknya: dua operasi akun Configuration yang mengembalikan daftar instrumen dan kondisi per instrumen. Keyakinan: **Tinggi** untuk bentuk kontrak ini (langsung dari YAML Trading); **Tidak diketahui** untuk daftar simbol aktual per akun, karena tidak ada di situs dan bergantung pada akun yang dipakai saat runtime.

| Operasi | Path | Fungsi |
|---|---|---|
| `getAvailableInstrumentList` | `GET /v1/configuration/accounts/{account_id}/instruments` | Daftar instrumen yang tersedia untuk satu akun |
| `getInstrumentCondition` | `GET /v1/configuration/accounts/{account_id}/instruments/{instrument}/conditions` | Kondisi (contract specs) satu instrumen pada satu akun |

### GET `/v1/configuration/accounts/{account_id}/instruments` — Get available instrument list

Returns only names of instruments available for the selected account. By default, the list includes configured instruments whose trading is disabled, including instruments restricted by Exness API policy. Indices are available for market data and trading through the Public Trading API, subject to instrument and account trading conditions and market sessions. The Stocks category remains restricted for market data and trading operations. These category restrictions do not hide existing orders, positions, or trading history, or prevent their transaction-event updates. Set `tradable_only=true` to return only unrestricted instruments enabled by the instrument and account trading conditions. Close-only instruments are included. This filter does not evaluate trading sessions: an included instrument can still report `trade_mode: trading_disabled` from the conditions endpoint during market closures.

- HTTP `200` (OK): `InstrumentNameListResponse` {instruments: array of `InstrumentName`}
- HTTP `400` (Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `401` (Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `403` (Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `404` (Account not found): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `429` (Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests.): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `503` (Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `500` (Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request.): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}

### GET `/v1/configuration/accounts/{account_id}/instruments/{instrument}/conditions` — Get instrument condition

Returns trading conditions, trading sessions and commission settings for one selected instrument. This response is the source of per-instrument trading validation inputs used by mutating trading methods: - `volume_min`, `volume_max`, `volume_step` for volume validation - `point_digits` for price precision and implied price step `10^-point_digits`

- HTTP `200` (OK): `InstrumentConditionResponse` {instrument:  allOf[`InstrumentName`], description: string, international_name: string, category: string, base_currency: string, quote_currency: string, margin_currency: string, point_digits: integer(int32), calc_mode: `CalculationMode` enum=[undefined, forex, forex_no_leverage, cfd, cfd_leverage], exec_mode: `ExecutionMode` enum=[undefined, instant, market], margin_percent:  allOf[`DecimalString`], contract_size:  allOf[`DecimalString`], volume_min:  allOf[`DecimalString`], volume_max:  allOf[`DecimalString`], volume_step:  allOf[`DecimalString`], swap_long:  allOf[`DecimalString`], swap_short:  allOf[`DecimalString`], swap_multipliers: array of `SwapMultiplier` {day: string, multiplier: integer(int32)}, trade_mode: `TradeMode` enum=[enabled, trading_disabled], order_types: array of `InstrumentOrderType` enum=[stop, limit, stoplimit, market], filling_modes: array of `FillingMode` enum=[fok, ioc, boc], trade_sessions: array of `InstrumentSession` {trade_mode: `TradeMode` enum=[enabled, trading_disabled], week_start_time: string, week_end_time: string}, commission_settings: `CommissionSettings` {commission_type: `CommissionType` enum=[undefined, per_lot_per_side, per_lot_per_trade, per_million_usd], commission_value: `Money` {amount: `DecimalString`, currency: string}}}
- HTTP `400` (Bad Request. Possible public error codes include: - `REQUEST_INVALID` - `REQUEST_INVALID_PARAMETERS` - `REQUEST_INVALID_PRICE` - `REQUEST_INVALID_TIMEFRAME` - `REQUEST_INVALID_TIME_RANGE` - `REQUEST_INVALID_COUNT` - `REQUEST_INVALID_LIMIT` - `REQUEST_INVALID_CURSOR` - `REQUEST_INVALID_PRICE_TYPE` - `REQUEST_INVALID_FILTER_COMBINATION` - `REQUEST_UNSUPPORTED_MEDIA_TYPE`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `401` (Authentication failed. Possible public error codes include: - `AUTH_INVALID_API_KEY` - `AUTH_INVALID_SIGNATURE`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `403` (Operation is not permitted for the authenticated API key, account, source IP, or operation scope. Possible public error codes include: - `AUTH_PERMISSION_DENIED` - `ACCOUNT_DISABLED` - `ACCOUNT_CLOSE_ONLY`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `404` (Account not found): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `429` (Public API endpoint quota exceeded. `REQUEST_RATE_LIMIT` is non-retryable automatically. Clients should use `GET /v1/configuration/accounts/{account_id}/limits` and local request accounting to calculate remaining quota before sending more requests.): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `503` (Service temporarily unavailable. Possible public error codes include: - `SYSTEM_TEMPORARY_UNAVAILABLE` - `MARKET_NO_QUOTES`): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}
- HTTP `500` (Internal Server Error The server encountered an unexpected condition that prevented it from fulfilling the request.): `ErrorResponse` {code: `PublicApiErrorCode` enum=[1, 2, 3, 1000, 1001, 1002, 2000, 2001, 2002, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3012, 3013, 3014, 3015, 4000, 4001, 4002, 4003, 4004, 5000, 5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 6000, 6001], error_message: string, description: string}

Implikasi praktis: kode Go harus memperlakukan daftar instrumen sebagai data runtime per akun — panggil daftar itu, lalu panggil conditions per simbol untuk mendapatkan spesifikasi kontraknya (schema lengkapnya tercantum pada detail kedua operasi di §3.2). Jangan meng-hardcode daftar simbol dari halaman web mana pun, karena situs ini tidak memuatnya. [3]

Catatan metodologi: pencarian kata “contract/specification/instrument” pada seluruh sitemap hanya menemukan halaman `get-available-instrument-list`, `get-instrument-condition`, dan `get-partner-tier-conditions` (yang terakhir adalah syarat kualifikasi tier partner, bukan trading contract, dan sudah tercakup di §6). [2]

## 9. Keterbatasan, Konflik Antar-Sumber, dan Celah

1. **`llms.txt` tidak lengkap dibanding sitemap.** Empat URL `/reference/` ada di sitemap tetapi tidak tercantum di `llms.txt`: halaman Host Discovery (overview + `get-trading-access-point`) dan dua operasi EXD Partnership (`get-exd-partner-wallet-balance`, `transfer-exd-to-clients`). Keempat URL itu tetap dihitung karena ada di sitemap dan YAML. [2][5][7][8]
2. **Snapshot `llms-full.txt` lebih tua.** Bertanggal 19 November 2026, sedangkan YAML dimuat 11 Desember 2026. Bila keduanya berbeda, YAML menang. [3]–[7][9]
3. **Method WebSocket.** YAML memodelkan subscription sebagai `POST`, llms.txt menyebutnya WebSocket. Keduanya dicatat apa adanya di §3. [3][8]
4. **Daftar simbol trading tidak ada di situs.** Lihat Bagian 8. Ini batasan data, bukan kelalaian pencarian: sitemap 162 URL diperiksa untuk istilah contract/instrument/specification. [2]
5. **MCP/AI-agents bukan kontrak OpenAPI.** Situs punya bagian MCP untuk AI assistants [1], tetapi sitemap dan YAML tidak memuat daftar operasi/tool MCP sebagai kontrak yang dapat dituliskan di sini; pencarian `llms-full.txt` untuk nama tool MCP tidak menemukan daftarnya. Halaman-halaman itu di luar definisi contract pada Bagian 1. [1][2][9]
6. **Guide adalah interpretasi.** Aturan perilaku Trading (async, snapshot, formula) dirujuk dari guide resmi [11][12]; bila guide dan YAML bertentangan, YAML yang berlaku untuk bentuk request/response.

## Kesimpulan

Tidak ada contract ke-82. Inventaris lengkapnya adalah 5 file OpenAPI YAML, 81 operasi, dan 154 nama skema komponen (Trading 89, Partnership 40, Payments 12, Accounts 10, Host Discovery 3), yang masing-masing tercantum di Bagian 3–7 dan Lampiran B. **Keyakinan: Tinggi.**

## Lampiran A. Semua URL `/reference/` (86 URL dari sitemap)

Sumber: `sitemap.xml` [2], diambil 14 Desember 2026.

1. [Deposit to a trial account](https://www.exness-api.com/reference/account/deposit-trial-account)
2. [Exness Account API](https://www.exness-api.com/reference/account/exness-account-api)
3. [Set execution type](https://www.exness-api.com/reference/account/patch-account-execution-type)
4. [Set desired leverage](https://www.exness-api.com/reference/account/patch-account-leverage-desired)
5. [https://www.exness-api.com/reference/host-discovery/exness-host-discovery-api](https://www.exness-api.com/reference/host-discovery/exness-host-discovery-api)
6. [https://www.exness-api.com/reference/host-discovery/get-trading-access-point](https://www.exness-api.com/reference/host-discovery/get-trading-access-point)
7. [Add clients to rebate group](https://www.exness-api.com/reference/partnership/add-rebate-group-clients)
8. [Archive referral-agent link](https://www.exness-api.com/reference/partnership/archive-referral-agent-link)
9. [Check client affiliation](https://www.exness-api.com/reference/partnership/check-partner-affiliation)
10. [Create campaign](https://www.exness-api.com/reference/partnership/create-campaign)
11. [Create campaign tracking link](https://www.exness-api.com/reference/partnership/create-campaign-link)
12. [Create custom partner code](https://www.exness-api.com/reference/partnership/create-partner-code)
13. [Create rebate group](https://www.exness-api.com/reference/partnership/create-rebate-group)
14. [Create rebate group rule](https://www.exness-api.com/reference/partnership/create-rebate-group-rule)
15. [Add referral agent](https://www.exness-api.com/reference/partnership/create-referral-agent-link)
16. [Set client account comment](https://www.exness-api.com/reference/partnership/create-report-client-comment)
17. [Delete rebate group](https://www.exness-api.com/reference/partnership/delete-rebate-group)
18. [Delete rebate group rule](https://www.exness-api.com/reference/partnership/delete-rebate-group-rule)
19. [Exness Partner API](https://www.exness-api.com/reference/partnership/exness-partner-api)
20. [Get campaign details](https://www.exness-api.com/reference/partnership/get-campaign)
21. [Get performance statistics (campaign)](https://www.exness-api.com/reference/partnership/get-campaign-conversion-report)
22. [Get default partner link](https://www.exness-api.com/reference/partnership/get-default-partner-link)
23. [https://www.exness-api.com/reference/partnership/get-exd-partner-wallet-balance](https://www.exness-api.com/reference/partnership/get-exd-partner-wallet-balance)
24. [Get performance statistics (IB)](https://www.exness-api.com/reference/partnership/get-ib-performance-report)
25. [Get reward rates per lot](https://www.exness-api.com/reference/partnership/get-lot-commission)
26. [Get partner summary](https://www.exness-api.com/reference/partnership/get-partner-summary)
27. [Get tier qualification requirements](https://www.exness-api.com/reference/partnership/get-partner-tier-conditions)
28. [Get tier fixed-per-lot matrices](https://www.exness-api.com/reference/partnership/get-partner-tier-fix-per-lot-matrix)
29. [Get partner tier status](https://www.exness-api.com/reference/partnership/get-partner-tier-state)
30. [Get progress reward calculation details](https://www.exness-api.com/reference/partnership/get-progress-reward-details)
31. [Get rebate group details](https://www.exness-api.com/reference/partnership/get-rebate-group)
32. [Get referral-agent details](https://www.exness-api.com/reference/partnership/get-referral-agent-link)
33. [Get campaigns list](https://www.exness-api.com/reference/partnership/list-campaigns)
34. [Get performance statistics (conversion)](https://www.exness-api.com/reference/partnership/list-conversion-reports)
35. [Get daily client registration counts](https://www.exness-api.com/reference/partnership/list-daily-client-registrations)
36. [Get client transactions](https://www.exness-api.com/reference/partnership/list-order-reports)
37. [Get partner links list](https://www.exness-api.com/reference/partnership/list-partner-links)
38. [Get transactions pending payment](https://www.exness-api.com/reference/partnership/list-pending-order-reports)
39. [Get progress rewards list](https://www.exness-api.com/reference/partnership/list-progress-reward-reports)
40. [Get grouped rebate batch totals](https://www.exness-api.com/reference/partnership/list-rebate-aggregates)
41. [Get rebate client accounts list](https://www.exness-api.com/reference/partnership/list-rebate-clients)
42. [Get rebate batch account rows](https://www.exness-api.com/reference/partnership/list-rebate-clients-by-rebate)
43. [Get rebate group client accounts list](https://www.exness-api.com/reference/partnership/list-rebate-group-clients)
44. [Get rebate group rules](https://www.exness-api.com/reference/partnership/list-rebate-group-rules)
45. [Get rebate groups list](https://www.exness-api.com/reference/partnership/list-rebate-groups)
46. [Get rebate history](https://www.exness-api.com/reference/partnership/list-rebate-history)
47. [Get rebate payment rows](https://www.exness-api.com/reference/partnership/list-rebate-payment-rebate-rows)
48. [Get rebate payments list](https://www.exness-api.com/reference/partnership/list-rebate-payments)
49. [Get rebate batches list](https://www.exness-api.com/reference/partnership/list-rebates)
50. [Get referral-agent links list](https://www.exness-api.com/reference/partnership/list-referral-agent-links)
51. [Get client accounts report](https://www.exness-api.com/reference/partnership/list-report-client-accounts)
52. [Get clients report](https://www.exness-api.com/reference/partnership/list-report-clients)
53. [Get reward history](https://www.exness-api.com/reference/partnership/list-reward-reports)
54. [Get second-level client accounts report](https://www.exness-api.com/reference/partnership/list-second-level-report-client-accounts)
55. [Get second-level reward history](https://www.exness-api.com/reference/partnership/list-second-level-reward-reports)
56. [Get subpartners report](https://www.exness-api.com/reference/partnership/list-subpartner-reports)
57. [Remove clients from rebate group](https://www.exness-api.com/reference/partnership/remove-rebate-group-clients)
58. [https://www.exness-api.com/reference/partnership/transfer-exd-to-clients](https://www.exness-api.com/reference/partnership/transfer-exd-to-clients)
59. [Update campaign](https://www.exness-api.com/reference/partnership/update-campaign)
60. [Update rebate settings for a client account](https://www.exness-api.com/reference/partnership/update-rebate-client)
61. [Set rebate percentage for client accounts](https://www.exness-api.com/reference/partnership/update-rebate-clients)
62. [Update rebate group](https://www.exness-api.com/reference/partnership/update-rebate-group)
63. [Update rebate group rule](https://www.exness-api.com/reference/partnership/update-rebate-group-rule)
64. [Update rebate row destinations](https://www.exness-api.com/reference/partnership/update-rebate-row-destinations)
65. [Rename referral-agent link](https://www.exness-api.com/reference/partnership/update-referral-agent-link)
66. [Create a transfer](https://www.exness-api.com/reference/payments/create-transfer)
67. [Exness Payments API](https://www.exness-api.com/reference/payments/exness-payments-api)
68. [Get account balance](https://www.exness-api.com/reference/payments/get-account-balance)
69. [Get a transfer](https://www.exness-api.com/reference/payments/get-transfer)
70. [Cancel pending or SLTP order](https://www.exness-api.com/reference/trading/cancel-pending-order)
71. [Close position](https://www.exness-api.com/reference/trading/close-position)
72. [Exness Trader API](https://www.exness-api.com/reference/trading/exness-trader-api)
73. [Get account info](https://www.exness-api.com/reference/trading/get-account-details)
74. [Get available instrument list](https://www.exness-api.com/reference/trading/get-available-instrument-list)
75. [Get candle history](https://www.exness-api.com/reference/trading/get-candle-history)
76. [Get deals history](https://www.exness-api.com/reference/trading/get-deals-history)
77. [Get instrument condition](https://www.exness-api.com/reference/trading/get-instrument-condition)
78. [Get API limits](https://www.exness-api.com/reference/trading/get-limits)
79. [Get operation status](https://www.exness-api.com/reference/trading/get-operation-status)
80. [Get orders history](https://www.exness-api.com/reference/trading/get-orders-history)
81. [Get snapshot](https://www.exness-api.com/reference/trading/get-trading-state-snapshot)
82. [Server events subscription](https://www.exness-api.com/reference/trading/get-ws-events)
83. [Ticks subscription](https://www.exness-api.com/reference/trading/get-ws-ticks)
84. [Modify active order](https://www.exness-api.com/reference/trading/modify-order)
85. [Open position](https://www.exness-api.com/reference/trading/open-position)
86. [Place pending order](https://www.exness-api.com/reference/trading/place-pending-order)

## Lampiran B. Nama Skema Komponen per API

### Trading (Trader API) (89 skema)

`AccountDetailsResponse`, `AccountSettings`, `AccountState`, `AccountStateEventPayload`, `AccountTradingStatus`, `AckResponse`, `ApiLimits`, `ApiRateLimit`, `CalculationMode`, `Candle`, `CandleBidAsk`, `CandleHistoryResponse`, `CandleSide`, `ClosePositionVolumeString`, `CommissionSettings`, `CommissionType`, `Deal`, `DealHistoryItem`, `DealsHistoryResponse`, `DecimalString`, `DeviationString`, `ErrorResponse`, `ExecutionMode`, `FillingMode`, `GlobalRestRateLimit`, `HmrPeriod`, `HmrPeriodEventType`, `HttpMethod`, `InstrumentConditionResponse`, `InstrumentEventAction`, `InstrumentName`, `InstrumentNameListResponse`, `InstrumentOrderType`, `InstrumentPriceString`, `InstrumentSession`, `InstrumentVolumeString`, `LimitsResponse`, `ModifyOrderRequest`, `Money`, `NewLimitOrderRequest`, `NewPendingOrderRequest`, `NewSltpOrderRequest`, `NewStopOrderRequest`, `OpenPositionRequest`, `OperationRequestLimits`, `OperationStatusResponse`, `Order`, `OrderHistoryItem`, `OrderReason`, `OrdersHistoryResponse`, `Position`, `PositiveDecimalString`, `ProfitAmount`, `PublicApiErrorCode`, `RestLimits`, `RestMethodLimits`, `SwapMultiplier`, `TradeMode`, `TradingAccountStateSubscription`, `TradingEventStatus`, `TradingEventType`, `TradingEventsSubscription`, `TradingHmrSubscription`, `TradingInstrumentsSubscription`, `TradingRequestType`, `TradingStateSnapshot`, `TradingSubscriptionType`, `TradingTransactionsSubscription`, `TransactionAccountState`, `TransactionPayload`, `UInt64String`, `WSAccountStateEvent`, `WSEventsCommandRequestData`, `WSEventsSubscribeRequestData`, `WSEventsUnsubscribeRequestData`, `WSHmrSnapshotEvent`, `WSHmrUpdateEvent`, `WSInstrumentEvent`, `WSTick`, `WSTicksSubscribeRequestData`, `WSTradingEvent`, `WSTradingStateSnapshotEvent`, `WSTradingTransactionEvent`, `WebSocketEndpointLimits`, `WebSocketGlobalAccountLimits`, `WebSocketLimits`, `WebSocketStrikeLimits`, `WebSocketTokenBucketLimit`, `WsErrorResponse`

### Host Discovery (3 skema)

`AccessPointResponse`, `ErrorResponseWithDescription`, `UInt64String`

### Accounts (Account API) (10 skema)

`AccountBadRequest`, `AccountValidationError`, `EmptyObjectResponse`, `ErrorResponseWithDescription`, `ExecutionTypeRequest`, `GatewayInvalidParameters`, `GatewayRateLimitError`, `LeverageDesiredRequest`, `TrialDepositRequest`, `UInt64String`

### Partnership (Partner API) (40 skema)

`AuthorizationFailedErrorResponse`, `BadGatewayErrorResponse`, `BadRequestErrorResponse`, `CampaignCreateBadRequestErrorResponse`, `CampaignUpdateBadRequestErrorResponse`, `CountTotals`, `DecimalString`, `ErrorDetail`, `ExdClientTransferOperation`, `ExdClientTransferRequest`, `ExdPartnerWallet`, `FixPerLotGroup`, `FixPerLotMatrix`, `FixPerLotTierReward`, `ForbiddenErrorResponse`, `GatewayTimeoutErrorResponse`, `IBCandidate`, `InternalServerErrorResponse`, `Money`, `NotFoundErrorResponse`, `PartnerAccount`, `PartnerCodeCreateResponse`, `PartnerLink`, `PartnerSummary`, `PartnerTierState`, `PartnershipErrorResponse`, `PublicApiErrorCode`, `RebateGroup`, `RebateGroupUpdate`, `RebateRule`, `ReferralAgentLinkDetails`, `ReferralAgentLinkListResponse`, `ReferralAgentLinkUpdateResult`, `ReferralAgentListItem`, `RequestProcessingErrorResponse`, `ServiceUnavailableErrorResponse`, `TierConditionsMeta`, `TierConditionsResponse`, `TierConditionsRow`, `TooManyRequestsErrorResponse`

### Payments (12 skema)

`AccountBalance`, `AccountId`, `Amount`, `ErrorResponse`, `Money`, `PublicApiErrorCode`, `SignedRequestData`, `Transfer`, `TransferCreated`, `TransferDestinationType`, `TransferId`, `TransferRequest`

## Daftar Sumber

[1] Exness API Developer Portal. “Exness API overview”. Diakses 14 Desember 2026. https://www.exness-api.com/
[2] Exness API Developer Portal. `sitemap.xml` (162 URL; 86 di antaranya `/reference/`). Diakses 14 Desember 2026. https://www.exness-api.com/sitemap.xml
[3] Exness. “Exness Trader API”, OpenAPI v1.0.2. Terakhir diubah 11 Desember 2026; diakses 14 Desember 2026. https://www.exness-api.com/openapi/trading.public.yaml
[4] Exness. “Exness Payments API”, OpenAPI v1.0.0. Terakhir diubah 11 Desember 2026; diakses 14 Desember 2026. https://www.exness-api.com/openapi/payments.public.yaml
[5] Exness. “Exness Partner API”, OpenAPI v1.1.0. Terakhir diubah 11 Desember 2026; diakses 14 Desember 2026. https://www.exness-api.com/openapi/partnership.public.yaml
[6] Exness. “Exness Account API”, OpenAPI v1.0.0. Terakhir diubah 11 Desember 2026; diakses 14 Desember 2026. https://www.exness-api.com/openapi/account.public.yaml
[7] Exness. “Exness Host Discovery API”, OpenAPI v1.0.0. Terakhir diubah 11 Desember 2026; diakses 14 Desember 2026. https://www.exness-api.com/openapi/host-discovery.public.yaml
[8] Exness API Developer Portal. `llms.txt`. Diakses 14 Desember 2026. https://www.exness-api.com/llms.txt
[9] Exness API Developer Portal. `llms-full.txt` (snapshot 19 November 2026). Diakses 14 Desember 2026. https://www.exness-api.com/llms-full.txt
[10] Exness. “Access Point / Host Discovery”. Diakses 14 Desember 2026. https://www.exness-api.com/trading/get-started/access-point-host-discovery
[11] Exness. “Runtime Semantics” (Trading guides). Diakses 14 Desember 2026. https://www.exness-api.com/trading/guides/runtime-semantics
[12] Exness. “Formulas & Calculations” (Trading guides). Diakses 14 Desember 2026. https://www.exness-api.com/trading/guides/formulas-calculations

Setiap halaman `/reference/` individual (81 halaman operasi) juga dibuka langsung saat pengumpulan data; judul tiap halamannya terverifikasi dari HTML-nya. URL-URL itu tercantum di Lampiran A dan pada kolom “Halaman reference” di Bagian 3–7.

