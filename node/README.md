# FastConnect Node.js Samples

Bộ sample minh họa 23 kịch bản sử dụng **FastConnect Node.js SDK** (`@ssi.developer/ssi-sdk`).

> Node.js là async sẵn nên mỗi kịch bản chỉ có **một file** (dùng top-level `await`), không tách sync/async như Python.

## Yêu cầu

- Node.js ≥ 18
- SDK `@ssi.developer/ssi-sdk` **3.4.2**, pin trong `package.json` (`"@ssi.developer/ssi-sdk": "3.4.2"`); `npm install` cài bản này từ npm (lệnh tương đương theo `AGENT.md` của SDK: `npm install @ssi.developer/ssi-sdk@3.4.2`). Muốn dùng SDK build từ source: đổi dependency thành `"file:<đường dẫn tới ssi-sdk-node>"` (đường dẫn phải đúng trên máy bạn).
- **Cảnh báo `package-lock.json` đang LỆCH `package.json`:** lock hiện còn trỏ `file:../../sdk/ssi-sdk-node` (3.0.5). Trước khi commit hoặc dùng `npm ci`, chạy `npm install --package-lock-only` (cần mạng/registry) để sinh lại lock rồi kiểm tra diff của lock; trước đó chỉ dùng `npm install`. Cài từ npm thật chưa được kiểm trong repo này (chỉ kiểm bằng tarball của SDK ở bản copy).
- Sample 20-23 yêu cầu **SDK ≥ 3.4.2** (dùng `unwrap`/`signatureEncoding`, `downloadOhlcByDate`, `subscribeOrderEventsWithAck`, `buildTopic`).

## Cài đặt & chạy

```bash
cd node
npm install            # cài SDK 3.4.2 (xem cảnh báo lock lệch ở mục Yêu cầu)

# Chạy các sample 01 đến 23
npm run sample:01      # Sample 01 — Auth & OTP
npm run sample:02      # Sample 02 — Index list
npm run sample:03      # Sample 03 — OHLC
npm run sample:04      # Sample 04 — Securities
npm run sample:05      # Sample 05 — Balance
npm run sample:06      # Sample 06 — Limit Order
npm run sample:07      # Sample 07 — Market Order
npm run sample:08      # Sample 08 — Order Status
npm run sample:09      # Sample 09 — Cancel Order
npm run sample:10      # Sample 10 — WebSocket Data
npm run sample:11      # Sample 11 — WebSocket Trading
npm run sample:12      # Sample 12 — MA Cross Auto Trade
npm run sample:13      # Sample 13 — Lệnh điều kiện FCO
npm run sample:14      # Sample 14 — Đặt/hủy lệnh theo lô (batch)
npm run sample:15      # Sample 15 — Vị thế & PPMMR (T0/T1/T2)
npm run sample:16      # Sample 16 — Quản lý subscription (board HNX, index VN30)
npm run sample:17      # Sample 17 — Trading WebSocket (mặc định chỉ đọc; TRADING_WS_PLACE=1 để gửi lệnh thật)
npm run sample:18      # Sample 18 — Bắt lỗi SDK, đọc retryAfterMs
npm run sample:19      # Sample 19 — Sự kiện doanh nghiệp (corporate actions, chỉ đọc)
npm run sample:20      # Sample 20 — Chữ ký trading WebSocket 401006/401008/401013 (không mạng, không gửi lệnh)
npm run sample:21      # Sample 21 — Tải file OHLC Parquet vào thư mục tạm (downloadOhlcBy*, gọi API thật)
npm run sample:22      # Sample 22 — subscribeOrderEventsWithAck (Trading WS thật, chỉ đọc)
npm run sample:23      # Sample 23 — Topic có danh sách mã buildTopic/buildTopics (hàm thuần, không mạng)

# Hoặc chạy trực tiếp bằng Node
node sample_01_auth.js
```

## Cấu hình (`config.js`)

Tất cả sample import config từ `config.js`. File này **không chứa credential**: nó đọc `../config.json`
ở gốc dự án tutorials (sao chép từ `config.example.json`, file đã được `.gitignore`):

| Khóa trong `config.json` | Ý nghĩa |
|---|---|
| `client_id`, `api_key`, `api_secret` | Credential do SSI cấp |
| `private_key` | RSA key (Base64 XML) dùng ký lệnh |
| `equity_account` / `derivative_account` | Số tài khoản (sample chỉ in dạng che `***1234`) |
| `otp` | Chỉ dùng ở lần authenticate đầu tiên |
| `log_level` | Tùy chọn: DEBUG/INFO/WARNING/ERROR (SDK che secret trong log) |

Thiếu giá trị bắt buộc thì sample dừng ngay (`assertConfigured`) thay vì gửi request với placeholder.
Biến môi trường tùy chọn: `FCO_OTP` (mã OTP một lần cho sample 13), `TRADING_WS_PLACE=1` (sample 17: bật gửi lệnh thật).

Sample 20 và 23 không dùng mạng và không đọc `config.json` (sample 20 chỉ dùng frame lỗi giả; sample 23 chỉ gọi hàm thuần). Sample 21 và 22 gọi API thật, cần `config.json`; sample 21 ghi file vào thư mục tạm của hệ điều hành (`ssi_ohlc`) và không tự xóa; sample 22 cần token có scope trading WS và `equity_account`, chỉ đọc.

> **Bảo mật:** không commit `config.json`, `token_cache.json` hay `shared_token.json`. Production nên đưa
> secret/private key vào vault hoặc biến môi trường.

## Token cache

`auth_helper.js` cache token vào `token_cache.json`:

- Lần đầu: `requestOtp()` / `authenticate()` / Polling Smart OTP → lưu token.
- Lần sau: load từ file, tự `refresh()` nếu hết hạn — không cần OTP lại.
- `token_cache.json` đã được `.gitignore` (chứa access/refresh token).

> Chạy `sample:01` trước để tạo token; các sample sau dùng lại từ cache.

## Danh sách sample

| # | File | Mô tả | OTP |
|---|------|-------|-----|
| 01 | `sample_01_auth.js` | Xác thực, Yêu cầu & Xác thực OTP / Push Smart OTP, lấy token | ✔ |
| 02 | `sample_02_index_list.js` | Danh sách chỉ số (VN-Index, HNX-Index...) | – |
| 03 | `sample_03_ohlc.js` | Dữ liệu nến K-line (OHLC) | – |
| 04 | `sample_04_securities.js` | Danh sách cổ phiếu theo sàn | – |
| 05 | `sample_05_balance.js` | Số dư & sức mua tài khoản | ✔ |
| 06 | `sample_06_limit_order.js` | Đặt lệnh giới hạn (LO) | ✔ |
| 07 | `sample_07_market_order.js` | Đặt lệnh thị trường (MTL) | ✔ |
| 08 | `sample_08_order_status.js` | Polling trạng thái lệnh | ✔ |
| 09 | `sample_09_cancel_order.js` | Hủy lệnh chưa khớp | ✔ |
| 10 | `sample_10_websocket_data.js` | Giá real-time (Trade/Quote/Room) | – |
| 11 | `sample_11_websocket_trading.js` | Trạng thái lệnh & danh mục real-time | ✔ |
| 12 | `sample_12_ma_cross_auto_trade.js` | Tự động giao dịch theo tín hiệu MA5 cắt MA10 | ✔ |
| 13 | `sample_13_fco_order.js` | Đặt & quản lý lệnh điều kiện FCO (GTD, Stop, Trailing Stop, OCO, Bull Bear), lịch sử trạng thái, OTP `FCO_OTP` | ✔ |
| 14 | `sample_14_batch_orders.js` | Đặt 3 lệnh LO mua SSI tại giá sàn trong 1 request rồi hủy cả lô; kết quả từng lệnh, `clientRequestId` riêng chống trùng. Không hỏi xác nhận (gửi lệnh THẬT) | ✔ |
| 15 | `sample_15_positions_ppmmr.js` | Vị thế (T1/T2 bán & mua), PPMMR (buy/sell T0/T1/T2, marginRatio, purchasingPower), phái sinh (chỉ đọc) | ✔ |
| 16 | `sample_16_streaming_advanced.js` | `onConnection`/`onData`, `subscribeBoard` (HNX) + `subscribeIndex` (VN30), nghe 30 giây, `listSubscription`, `unsubscribe*` | – |
| 17 | `sample_17_trading_ws.js` | Đặt rồi hủy 1 lệnh LO mua SSI tại giá sàn (chỉ khi `TRADING_WS_PLACE=1`), truy vấn vị thế và sổ lệnh qua trading WebSocket | ✔ |
| 18 | `sample_18_error_handling.js` | Bắt lỗi SDK khi gọi API đọc: `RateLimitError.retryAfterMs`, `ValidationError`, `ForbiddenError` (trước `AuthenticationError`), `APIError`; chỉ gọi market data | – |
| 19 | `sample_19_corporate_actions.js` | Cổ tức/thưởng/quyền mua hôm nay và 5 ngày gần nhất (`getCorporateActions`, `getCorporateActionsHistorical`, tối đa 5 ngày mỗi lần gọi), lọc mã SSI và ngôn ngữ `en`; chỉ đọc | – |
| 20 | `sample_20_trading_ws_signature.js` | `signatureEncoding` và lỗi chữ ký 401006/401008/401013 (frame giả qua `unwrap`): lệnh không được thực thi và không được gửi lại; không mạng, không gửi lệnh | – |
| 21 | `sample_21_ohlc_file_download.js` | Tải file OHLC (`downloadOhlcByDate`, `downloadOhlcDailyHistory`): tên file, kỳ phủ, `alreadyExisted`, ghi vào thư mục tạm; gọi API thật, chưa kiểm với server thật | – |
| 22 | `sample_22_subscribe_with_ack.js` | `subscribeOrderEventsWithAck`: kết nối Trading WS thật, in kết quả ack; chỉ đọc; chưa kiểm với server thật | ✔ |
| 23 | `sample_23_topic_filter_list.js` | `buildTopic` / `buildTopics` với danh sách mã (`trade.SSI-VND-HPG@tick`), mã được viết hoa, dấu phẩy bị `ValidationError`; hàm thuần, không mạng | – |

> **Cảnh báo:** sample 06, 07, 09, 12, 13, 14 (và 17 khi bật `TRADING_WS_PLACE=1`) **gửi lệnh thật** lên
> tài khoản trong `config.json`. Chỉ chạy trên tài khoản thử nghiệm hoặc khi hiểu rõ rủi ro.
>
> Các sample WebSocket (10, 11, 12) cần ping định kỳ (SDK không tự ping) và tự dừng sau thời gian
> chờ hoặc khi nhấn `Ctrl+C`. Sample 16 không ping, chỉ nghe 30 giây rồi hủy đăng ký. Sample 17 mặc định chỉ đọc (kết nối, truy vấn vị thế và sổ lệnh), chỉ gửi lệnh khi đặt `TRADING_WS_PLACE=1`.
> Sample 03 dùng `getOhlcAll`/`iterOhlc` để lấy hết các trang; khung `1w`/`1M` không được hỗ trợ.
>
> Sample 20 và 23 không dùng mạng. Sample 21 và 22 gọi API thật nhưng chưa được kiểm với server thật (SDK ghi nhận tải file OHLC và subscribe-with-ack chưa kiểm); chạy trên UAT trước.
> Sample 22 chỉ đọc, không đặt lệnh.

## API SDK dùng trong sample

| Class | Mục đích | Dùng ở sample |
|---|---|---|
| `Auth` | Xác thực, quản lý token | tất cả trừ 20, 23 |
| `Data` → `marketData` | Index, OHLC, securities, master data, sự kiện doanh nghiệp; tải file OHLC `downloadOhlcBy*` / `downloadOhlcDailyHistory` (3.4.2) | 02, 03, 04, 12, 14, 17, 18, 19; 21 (tải file) |
| `Trading` → `account` / `trading` / `portfolio` | Tài khoản, đặt/hủy lệnh (kể cả batch), số dư, vị thế, PPMMR, sổ lệnh | 01, 05–09, 12–15 |
| `Stream` → `streaming` | WebSocket real-time | 10, 11, 12, 16 |
| `tradingWs` (`@ssi.developer/ssi-sdk`) | Trading WebSocket; `unwrap`, `signatureEncoding` và `subscribeOrderEventsWithAck` (3.4.2) | 17, 22 (kết nối thật); 20 chỉ dùng `unwrap`, không kết nối |
| `buildTopic`, `buildTopics` | Dựng và kiểm tra chuỗi topic, kể cả danh sách mã nối bằng `-` (3.4.2) | 23 (hàm thuần) |
| `ServerErrorCode` | Tên mã lỗi của server (ở sample 20: các mã chữ ký 401006/401008/401013) | 20 |
