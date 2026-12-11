# FastConnect Go SDK Samples

## Cấu hình (`config.json`)

Các file sample trong thư mục Go tự động đọc cấu hình từ `../config.json` hoặc `config.json`.

1. Tạo tệp `config.json` tại thư mục gốc dự án (nếu chưa có):
   ```bash
   cp ../config.example.json ../config.json
   ```
2. Điền các thông số kết nối API (`client_id`, `api_key`, `api_secret`, `private_key`, `equity_account`, `otp`) vào `config.json`.

## Cài đặt SDK (pin 3.4.2)

```bash
go get github.com/SSI-Securities-Inc/ssi-sdk-go/v3@v3.4.2
```

`go/go.mod` ghi `require .../v3 v3.4.2` nhưng vẫn giữ dòng `replace` trỏ tới thư mục SDK local (`../../sdk/ssi-sdk-go`; sửa đường dẫn cho đúng máy bạn), nên bản thực sự được build là SDK local; pin này là danh nghĩa. Muốn dùng bản v3.4.2 từ module proxy: bỏ dòng `replace` rồi chạy `go mod tidy` (cần mạng; `go.sum` sẽ được sinh lại). Bản 3.4.2 chưa được kiểm với server SSI thật (sample 21 và 22 gọi API thật, chưa có lần chạy thật trong repo này).

## Hướng dẫn chạy từng Sample

```bash
cd go

# Sample 01 — Auth & Request/Verify OTP
go run sample_01_auth.go

# Sample 2 — Index list
go run sample_02_index_list.go

# Sample 3 — OHLC
go run sample_03_ohlc.go

# Sample 4 — Securities
go run sample_04_securities.go

# Sample 5 — Balance
go run sample_05_balance.go

# Sample 6 — Limit order
go run sample_06_limit_order.go

# Sample 7 — Market order
go run sample_07_market_order.go

# Sample 8 — Order status
go run sample_08_order_status.go

# Sample 9 — Cancel order
go run sample_09_cancel_order.go

# Sample 10 — WebSocket market data
go run sample_10_websocket_data.go

# Sample 11 — WebSocket trading
go run sample_11_websocket_trading.go

# Sample 12 — MA cross auto trade
go run sample_12_ma_cross_auto_trade.go

# Sample 13 — FCO order
go run sample_13_fco_order.go

# Sample 14 — Batch orders (GỬI LỆNH THẬT, hỏi xác nhận YES trước khi gửi)
go run sample_14_batch_orders.go

# Sample 15 — Positions & PPMMR (T0/T1/T2, chỉ đọc)
go run sample_15_positions_ppmmr.go

# Sample 16 — Quản lý subscription (board HNX, index VN30, ListSubscription; không cần OTP/tài khoản)
go run sample_16_streaming_advanced.go

# Sample 17 — Trading WebSocket (GỬI LỆNH THẬT, hỏi xác nhận YES)
go run sample_17_trading_ws.go

# Sample 18 — Bắt lỗi SDK, đọc RetryAfterMs (chỉ gọi API đọc, không đặt lệnh)
go run sample_18_error_handling.go

# Sample 19 — Sự kiện doanh nghiệp (cổ tức, cổ phiếu thưởng, quyền mua; chỉ đọc)
go run sample_19_corporate_actions.go

# --- Sample 20-23 (SDK >= 3.4.2) ---

# Sample 20 — Chữ ký trading WebSocket và lỗi 401006/401008/401013 (không mạng, không cần config.json, không kết nối, không ký, không đặt lệnh)
go run sample_20_trading_ws_signature.go

# Sample 21 — Tải file OHLC Parquet vào thư mục tạm (API thật, cần config.json)
go run sample_21_ohlc_file_download.go

# Sample 22 — SubscribeOrderEventsWithAck (Trading WS thật, chỉ đọc, cần config.json)
go run sample_22_subscribe_with_ack.go

# Sample 23 — Topic filter dạng danh sách mã (stream.BuildTopic / BuildTopics; hàm thuần, không mạng)
go run sample_23_topic_filter_list.go
```

Lưu ý:

- Sample 14 và 17 gửi lệnh mua thật ở giá sàn rồi hủy ngay; chỉ chạy trên tài khoản bạn được phép giao dịch. Cả hai cần `private_key` và `equity_account`.
- Sample 17 dùng package `tradingws` (`github.com/SSI-Securities-Inc/ssi-sdk-go/v3/tradingws`).
- Mọi thời gian trong SDK 3.3.0 tính bằng mili-giây (`*Ms`), ví dụ `Stream.Wait(&timeoutMs)`.
- Các sample thiếu `client_id`, `api_key`, `api_secret` sẽ dừng ngay, không có giá trị mặc định.

## Sample 20-23: cập nhật SDK 3.4.2

Yêu cầu SDK `3.4.2` trở lên (xem mục Cài đặt SDK ở đầu file).

| Sample | Nội dung | Mạng / `config.json` |
|---|---|---|
| 20 | Chữ ký trading WebSocket: `tradingws.Unwrap`, `WithSignatureEncoding`, lỗi 401006/401008/401013 (frame giả) | không / không |
| 21 | Tải file OHLC Parquet: `market.DownloadOHLCByDate` / `DownloadOHLCDailyHistory` vào `os.TempDir()/ssi_ohlc` (không tự xóa); chưa kiểm với server thật | có / có |
| 22 | `SubscribeOrderEventsWithAck` trên Trading WS thật, chỉ đọc, không đặt lệnh; cần `equity_account` và token có scope trading WS; chưa kiểm với server thật | có / có |
| 23 | `stream.BuildTopic` / `BuildTopics` với danh sách mã nối bằng `-` (tối đa 100 mã khác nhau), `@*`; hàm thuần | không / không |

- Mỗi sample là một file `package main` riêng: chạy từng file bằng `go run <file>`; không dùng `go run .`, `go build ./...` hay `go vet ./...` cho cả thư mục (sẽ báo `main redeclared`).
- Sample 20 không kết nối, không ký, không dùng `private_key`. Luồng đặt lệnh qua trading WebSocket (có hỏi xác nhận `YES`) nằm ở sample 17.

Những thay đổi hành vi của SDK 3.4.2 cần chú ý khi nâng cấp:

- GET tự retry mặc định 3 lần với `ssi.NewConfig`. `Config{...}` viết tay (không qua `NewConfig`) có `MaxGetRetries = 0`, tức là tắt retry. Xấu nhất một GET mất 4 lần gọi và tối đa 15 giây chờ; cần timeout ngắn thì đặt `MaxGetRetries = 0`.
- HTTP 403 trên REST và stream là `*ssisdk.ForbiddenError`. Dùng `errors.As`; ép kiểu thường `err.(*ssisdk.AuthenticationError)` hay `case *ssisdk.AuthenticationError` trong type switch không còn khớp 403. Kiểm `*SmartOTPRejectedError` và `*ForbiddenError` trước `*AuthenticationError`.
- Hàm danh sách của `market.Service` trả `*APIError` khi body có `code` khác 200/204, kể cả khi có `data`.
- Chữ ký trading WebSocket mặc định (`auto`) ký hex và không tự gửi lại bằng kiểu khác khi bị từ chối (401006/401008/401013). API key đăng ký chữ ký base64 phải đặt `tradingws.WithSignatureEncoding(tradingws.EncodingBase64)`.
- Tài liệu của SDK ghi các hành vi mới này chưa được kiểm với server thật: hãy chạy hồi quy trên UAT trước khi dùng production.
