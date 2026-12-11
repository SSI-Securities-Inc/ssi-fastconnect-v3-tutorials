# SSI FastConnect API Sample Codes

Tài liệu hướng dẫn và mã nguồn mẫu tích hợp hệ thống giao dịch chứng khoán của SSI (Saigon Securities Incorporation) qua **SSI FastConnect API**.

### Ngôn ngữ hỗ trợ
- [x] **Go** (bao gồm các mẫu từ Sample 01 đến 23)
- [x] **Python** (bao gồm các mẫu từ Sample 01 đến 23, cả phiên bản đồng bộ - synchronous và bất đồng bộ - asynchronous; riêng Sample 23 chỉ có bản đồng bộ)
- [x] **Node.js** (bao gồm các mẫu từ Sample 01 đến 23)
- [x] **.NET** (bao gồm các mẫu từ Sample 01 đến 23)

## Mục lục
- [Giới thiệu](#giới-thiệu)
- [Tính năng cốt lõi](#tính-năng-cốt-lõi)
- [Hướng dẫn cấu hình](#hướng-dẫn-cấu-hình)
- [Cách chạy mẫu Go](#cách-chạy-mẫu-go)
- [Cách chạy mẫu Python](#cách-chạy-mẫu-python)
- [Cách chạy mẫu Node.js](#cách-chạy-mẫu-nodejs)
- [Cách chạy mẫu .NET](#cách-chạy-mẫu-dotnet)
- [Luồng hoạt động chính](#luồng-hoạt-động-chính)
- [Lưu ý quan trọng](#lưu-ý-quan-trọng)

---

## Giới thiệu
Bộ mã nguồn này cung cấp các ví dụ thực tế giúp nhà phát triển nhanh chóng nắm bắt cách thức giao tiếp với cổng API của SSI để thực hiện:
* Truy vấn thông tin tài khoản và số dư.
* Lấy dữ liệu thị trường (chỉ số, thông tin cổ phiếu, dữ liệu nến lịch sử và intraday).
* Thực hiện giao dịch (đặt lệnh LO, lệnh MP, hủy lệnh, theo dõi trạng thái lệnh, đặt & quản lý lệnh điều kiện FCO).
* Đăng ký nhận dữ liệu thời gian thực (real-time stream) qua kết nối WebSocket bảo mật.
* Triển khai chiến thuật giao dịch tự động hóa cơ bản (ví dụ: giao cắt đường trung bình động MA).

---


## Tính năng cốt lõi

### 1. Cơ chế quản lý Token (Token Cache)
Tránh việc gọi lại luồng xác thực (`authenticate`) và OTP ở mỗi lần khởi chạy thông qua cơ chế lưu trữ cục bộ:
* **Tệp lưu trữ:** `token_cache.json` (tự động tạo sau lần đăng nhập đầu tiên).
* **Quy trình:**
  1. Kiểm tra và tải token đã lưu từ cache cục bộ.
  2. Nếu chưa có token, gọi hàm xác thực lần đầu (có thể yêu cầu OTP) rồi lưu xuống đĩa.
  3. Nếu token còn hạn, sử dụng trực tiếp mà không cần tương tác qua mạng.
  4. Nếu token đã hết hạn nhưng Refresh Token còn hạn, hệ thống tự động làm mới để lấy Access Token mới và cập nhật tệp cache.

### 2. Danh sách các mã nguồn mẫu (Samples)

Dưới đây là chi tiết các mẫu kiểm thử tương ứng theo từng ngôn ngữ:

| Stt | Tính năng | Tệp nguồn Go | Tệp nguồn Python | Tệp nguồn Node.js | Tệp nguồn .NET | Mô tả chi tiết |
|---|---|---|---|---|---|---|
| **01** | Xác thực & OTP | `sample_01_auth.go` | `sample_01_auth.py`<br>`sample_01_auth_async.py` | `sample_01_auth.js` | `Sample01Auth.cs` | Thiết lập kết nối ban đầu, yêu cầu/xác thực OTP (SMS/Email hoặc Smart OTP Push Polling), lấy token và ghi nhận tài khoản khả dụng. |
| **02** | Chỉ số thị trường | `sample_02_index_list.go` | `sample_02_index_list.py`<br>`sample_02_index_list_async.py` | `sample_02_index_list.js` | `Sample02IndexList.cs` | Lấy danh sách chỉ số (VN-Index, HNX-Index...) và chi tiết từng chỉ số theo sàn. |
| **03** | Dữ liệu nến (OHLC) | `sample_03_ohlc.go` | `sample_03_ohlc.py`<br>`sample_03_ohlc_async.py` | `sample_03_ohlc.js` | `Sample03Ohlc.cs` | Lấy mảng dữ liệu giá (Mở, Cao, Thấp, Đóng, Khối lượng) theo các khung thời gian linh hoạt (1m, 5m, 1h, 1d...). |
| **04** | Danh sách cổ phiếu | `sample_04_securities.go` | `sample_04_securities.py`<br>`sample_04_securities_async.py` | `sample_04_securities.js` | `Sample04Securities.cs` | Truy vấn thông tin chi tiết của một mã hoặc danh sách mã theo sàn giao dịch & Master Data. |
| **05** | Số dư tài khoản | `sample_05_balance.go` | `sample_05_balance.py`<br>`sample_05_balance_async.py` | `sample_05_balance.js` | `Sample05Balance.cs` | Kiểm tra số dư khả dụng, tiền ký quỹ cho tiểu khoản thường (equity) hoặc phái sinh (derivative). |
| **06** | Đặt lệnh giới hạn | `sample_06_limit_order.go` | `sample_06_limit_order.py`<br>`sample_06_limit_order_async.py` | `sample_06_limit_order.js` | `Sample06LimitOrder.cs` | Gửi lệnh mua hoặc bán cổ phiếu với mức giá giới hạn (LO) mong muốn. |
| **07** | Đặt lệnh thị trường | `sample_07_market_order.go` | `sample_07_market_order.py`<br>`sample_07_market_order_async.py` | `sample_07_market_order.js` | `Sample07MarketOrder.cs` | Gửi lệnh mua hoặc bán theo giá thị trường (MP/MTL...) nhằm ưu tiên khớp ngay lập tức. |
| **08** | Trạng thái lệnh | `sample_08_order_status.go` | `sample_08_order_status.py`<br>`sample_08_order_status_async.py` | `sample_08_order_status.js` | `Sample08OrderStatus.cs` | Kiểm tra lịch sử đặt lệnh trong ngày hoặc quá khứ của một tài khoản cụ thể. |
| **09** | Hủy lệnh | `sample_09_cancel_order.go` | `sample_09_cancel_order.py`<br>`sample_09_cancel_order_async.py` | `sample_09_cancel_order.js` | `Sample09CancelOrder.cs` | Hủy phần khối lượng chưa khớp của lệnh giới hạn đang ở trạng thái chờ khớp. |
| **10** | WebSocket Thị trường | `sample_10_websocket_data.go` | `sample_10_websocket_data.py`<br>`sample_10_websocket_data_async.py` | `sample_10_websocket_data.js` | `Sample10WebsocketData.cs` | Nhận luồng dữ liệu thời gian thực (giá khớp, thông tin bảng giá, room khối ngoại) bằng kết nối WebSocket. |
| **11** | WebSocket Giao dịch | `sample_11_websocket_trading.go` | `sample_11_websocket_trading.py`<br>`sample_11_websocket_trading_async.py` | `sample_11_websocket_trading.js` | `Sample11WebsocketTrading.cs` | Lắng nghe các thay đổi tức thời về trạng thái khớp lệnh và danh mục tài sản của người dùng. |
| **12** | Chiến thuật MA Cross | `sample_12_ma_cross_auto_trade.go` | `sample_12_ma_cross_auto_trade.py`<br>`sample_12_ma_cross_auto_trade_async.py` | `sample_12_ma_cross_auto_trade.js` | `Sample12MaCrossAutoTrade.cs` | Mô phỏng hệ thống tự động hóa hoàn chỉnh: Tính toán MA5/MA10, tạo tín hiệu giao dịch, kiểm tra điều kiện rủi ro, đặt lệnh và theo dõi. |
| **13** | Lệnh điều kiện (FCO) | `sample_13_fco_order.go` | `sample_13_fco_order.py`<br>`sample_13_fco_order_async.py` | `sample_13_fco_order.js` | `Sample13FcoOrder.cs` | Đặt và quản lý toàn bộ các loại lệnh điều kiện FCO (GTD, Stop, Stop Limit, Trailing Stop, Trailing Stop Limit, OCO, Bull Bear, truy vấn & hủy lệnh FCO). |
| **14** | Đặt/hủy lệnh hàng loạt (Batch) | `sample_14_batch_orders.go` | `sample_14_batch_orders.py`<br>`sample_14_batch_orders_async.py` | `sample_14_batch_orders.js` | `Sample14BatchOrders.cs` | Đặt 3 lệnh LO mua SSI tại giá sàn (lấy từ master data) trong một request, đọc kết quả từng lệnh rồi hủy cả lô (`POST`/`DELETE /order/batch`). Mỗi lệnh có `client_request_id` riêng (idempotency). Gửi lệnh THẬT. |
| **15** | Vị thế & sức mua (Positions, PPMMR) | `sample_15_positions_ppmmr.go` | `sample_15_positions_ppmmr.py`<br>`sample_15_positions_ppmmr_async.py` | `sample_15_positions_ppmmr.js` | `Sample15PositionsPpmmr.cs` | Xem vị thế cổ phiếu (SL chờ về T1/T2, cả mua và bán), sức mua và tỷ lệ ký quỹ PPMMR (tiền mua/bán T0/T1/T2); thêm vị thế và PPMMR phái sinh nếu có `derivative_account`. Chỉ đọc. |
| **16** | WebSocket nâng cao | `sample_16_streaming_advanced.go` | `sample_16_streaming_advanced.py`<br>`sample_16_streaming_advanced_async.py` | `sample_16_streaming_advanced.js` | `Sample16StreamingAdvanced.cs` | Quản lý subscription trên một kết nối streaming dữ liệu thị trường: theo dõi kết nối, subscribe cả sàn HNX (board) và rổ VN30 (index), nghe 30 giây (chỉ đếm message), `list_subscription`, hủy từng phần rồi hủy tất cả. Không cần OTP hay tài khoản. |
| **17** | WebSocket đặt lệnh | `sample_17_trading_ws.go` | `sample_17_trading_ws.py`<br>`sample_17_trading_ws_async.py` | `sample_17_trading_ws.js` | `Sample17TradingWs.cs` | Đặt rồi hủy 1 lệnh LO mua SSI tại giá sàn qua Trading WebSocket, sau đó truy vấn vị thế và sổ lệnh. Gửi lệnh THẬT (Python/Go hỏi gõ `YES`; Node.js mặc định chỉ đọc, chỉ gửi khi `TRADING_WS_PLACE=1`). .NET chỉ đọc: truy vấn và nghe sự kiện lệnh, không đặt/hủy. |
| **18** | Xử lý lỗi & rate limit | `sample_18_error_handling.go` | `sample_18_error_handling.py`<br>`sample_18_error_handling_async.py` | `sample_18_error_handling.js` | `Sample18ErrorHandling.cs` | Bắt đúng loại lỗi của SDK khi gọi API đọc (market data): `RateLimitError` (đọc `retry_after_ms`), `ValidationError`, `ForbiddenError` (403, đặt trước `AuthenticationError`), `AuthenticationError`, `APIError`. Không đặt lệnh, không in headers/body/cấu hình. |
| **19** | Sự kiện doanh nghiệp (Corporate actions) | `sample_19_corporate_actions.go` | `sample_19_corporate_actions.py`<br>`sample_19_corporate_actions_async.py` | `sample_19_corporate_actions.js` | `Sample19CorporateActions.cs` | Xem cổ tức, cổ phiếu thưởng, quyền mua của hôm nay hoặc một khoảng ngày trong quá khứ (tối đa 5 ngày mỗi lần gọi), lọc theo mã và ngôn ngữ. Chỉ đọc dữ liệu. |
| **20** | Chữ ký Trading WebSocket (SDK 3.4.2) | `sample_20_trading_ws_signature.go` | `sample_20_trading_ws_signature.py`<br>`sample_20_trading_ws_signature_async.py` | `sample_20_trading_ws_signature.js` | `Sample20TradingWsSignature.cs` | `signature_encoding` (auto/hex/base64) và cách đọc lỗi chữ ký 401006/401008/401013 bằng frame lỗi giả. Không dùng mạng, không cần `config.json`, không ký, không đặt lệnh. |
| **21** | Tải file OHLC Parquet (SDK 3.4.2) | `sample_21_ohlc_file_download.go` | `sample_21_ohlc_file_download.py`<br>`sample_21_ohlc_file_download_async.py` | `sample_21_ohlc_file_download.js` | `Sample21OhlcFileDownload.cs` | Tải lịch sử OHLC dạng file Parquet vào thư mục tạm bằng `download_ohlc_by_date` (1m, 15m) và `download_ohlc_daily_history` (1d); in tên file, kỳ phủ, kích thước, `already_existed` (gọi lại không tải lại). Gọi API thật, cần `config.json` và token (không cần OTP). Chưa kiểm với server thật. |
| **22** | `subscribe_with_ack` (SDK 3.4.2) | `sample_22_subscribe_with_ack.go` | `sample_22_subscribe_with_ack.py`<br>`sample_22_subscribe_with_ack_async.py` | `sample_22_subscribe_with_ack.js` | `Sample22SubscribeWithAck.cs` | Kết nối Trading WebSocket thật, `subscribe_order_events_with_ack` cho tài khoản `equity_account`, chờ ack và in `status`/`subscribed`/`partial`/`rejected`/`unparsed`, rồi unsubscribe và đóng. Chỉ đọc, không đặt lệnh. Cần `config.json` và token có scope trading WS. Chưa kiểm với server thật. |
| **23** | Topic filter dạng danh sách mã (SDK 3.4.2) | `sample_23_topic_filter_list.go` | `sample_23_topic_filter_list.py` (chỉ bản đồng bộ) | `sample_23_topic_filter_list.js` | `Sample23TopicFilterList.cs` | Dựng topic dạng danh sách mã nối bằng `-` (ví dụ `trade.SSI-VND-HPG@tick`, tối đa 100 mã khác nhau) bằng `build_topic` / `build_topics`. Hàm thuần, không dùng mạng, không cần `config.json`. |

Sample 01-19, 21 và 22 gọi API thật và cần `config.json`. Sample 20 và 23 không dùng mạng và không cần `config.json` (xem [Lưu ý quan trọng](#lưu-ý-quan-trọng)).

---

## Hướng dẫn cấu hình

Trước khi chạy các mẫu gọi API thật (01-19, 21, 22), bạn cần điền thông tin tài khoản được cấp từ hệ thống SSI FastConnect vào phần cấu hình. Sample 20 và 23 không cần bước này.

### Cách 1: Sử dụng tệp `config.json` chung (Khuyến nghị)
Tất cả các ngôn ngữ (Python, .NET, Node.js, Go) đều được thiết lập tự động đọc thông số từ tệp `config.json` đặt tại **thư mục gốc** của dự án (`ssi-fastconnect-v3-tutorials/config.json`).

1. Tạo tệp `config.json` bằng cách copy từ tệp mẫu `config.example.json`:
   ```bash
   cp config.example.json config.json
   ```
2. Mở `config.json` và thay đổi các tham số tương ứng:
   ```json
   {
     "client_id": "YOUR_CLIENT_ID",
     "api_key": "YOUR_API_KEY",
     "api_secret": "YOUR_API_SECRET",
     "private_key": "-----BEGIN RSA PRIVATE KEY-----\nYOUR_PRIVATE_KEY_HERE\n-----END RSA PRIVATE KEY-----",
     "equity_account": "YOUR_EQUITY_ACCOUNT_NO",
     "derivative_account": "YOUR_DERIVATIVE_ACCOUNT_NO",
     "otp": "YOUR_OTP_CODE",
     "log_level": "INFO"
   }
   ```

### Cách 2: Cấu hình trực tiếp trong từng ngôn ngữ
Nếu không dùng `config.json`, bạn có thể cập nhật tham số trực tiếp trong file config của từng ngôn ngữ:
* **Python:** Cập nhật `python/config.py`
* **.NET:** Cập nhật `dotnet/SampleConfig.cs`
* **Node.js:** Cập nhật `node/config.js`
* **Go:** Cập nhật hàm `loadConfig()` hoặc struct cấu hình trong các file `go/sample_*.go`

### Giải thích các tham số cấu hình
* **`client_id`**: Định danh khách hàng đăng ký dịch vụ FastConnect API.
* **`api_key`**: Khóa API được cấp từ SSI Developer Portal.
* **`api_secret`**: Secret key dùng để ký hoặc xác thực thông điệp API.
* **`private_key`**: Chuỗi RSA Private Key (định dạng PEM hoặc XML Base64) dùng để ký giao dịch/lệnh.
* **`equity_account`**: Số tài khoản chứng khoán cơ sở (ví dụ: `123C456789`).
* **`derivative_account`**: Số tài khoản phái sinh (nếu giao dịch phái sinh).
* **`otp`**: Mã OTP 6 số (chỉ sử dụng cho lần đầu đăng nhập nếu tài khoản không dùng Smart OTP Push Notification).

> [!WARNING]
> File `config.json` và `token_cache.json` đã được đưa vào `.gitignore`. Không bao giờ commit các thông tin bí mật cấu hình (`api_secret`, `private_key`) lên kho mã nguồn công khai.

---

## Cách chạy từng mẫu kiểm thử (Samples)

### 1. Python
```bash
cd python

# Sample 01 — Xác thực & OTP (SMS/Email / Push Smart OTP)
python sample_01_auth.py             # Phiên bản đồng bộ
python sample_01_auth_async.py       # Phiên bản bất đồng bộ

# Sample 02 — Chỉ số thị trường (Index)
python sample_02_index_list.py
python sample_02_index_list_async.py

# Sample 03 — Dữ liệu nến (OHLC)
python sample_03_ohlc.py
python sample_03_ohlc_async.py

# Sample 04 — Danh sách cổ phiếu
python sample_04_securities.py
python sample_04_securities_async.py

# Sample 05 — Số dư tài khoản (Account Balance)
python sample_05_balance.py
python sample_05_balance_async.py

# Sample 06 — Đặt lệnh Limit (LO)
python sample_06_limit_order.py
python sample_06_limit_order_async.py

# Sample 07 — Đặt lệnh Market (MP)
python sample_07_market_order.py
python sample_07_market_order_async.py

# Sample 08 — Trạng thái lệnh
python sample_08_order_status.py
python sample_08_order_status_async.py

# Sample 09 — Hủy lệnh
python sample_09_cancel_order.py
python sample_09_cancel_order_async.py

# Sample 10 — WebSocket dữ liệu thị trường real-time
python sample_10_websocket_data.py
python sample_10_websocket_data_async.py

# Sample 11 — WebSocket trading real-time
python sample_11_websocket_trading.py
python sample_11_websocket_trading_async.py

# Sample 12 — Tự động giao dịch theo MA Cross
python sample_12_ma_cross_auto_trade.py
python sample_12_ma_cross_auto_trade_async.py

# Sample 13 — Đặt & quản lý lệnh điều kiện FCO
python sample_13_fco_order.py
python sample_13_fco_order_async.py

# Sample 14 — Đặt/hủy lệnh hàng loạt (Batch)
python sample_14_batch_orders.py
python sample_14_batch_orders_async.py

# Sample 15 — Vị thế & sức mua (Positions, PPMMR)
python sample_15_positions_ppmmr.py
python sample_15_positions_ppmmr_async.py

# Sample 16 — WebSocket nâng cao (board/index, sự kiện kết nối)
python sample_16_streaming_advanced.py
python sample_16_streaming_advanced_async.py

# Sample 17 — Trading WebSocket
python sample_17_trading_ws.py
python sample_17_trading_ws_async.py

# Sample 18 — Xử lý lỗi & rate limit
python sample_18_error_handling.py
python sample_18_error_handling_async.py

# Sample 19 — Sự kiện doanh nghiệp (Corporate actions)
python sample_19_corporate_actions.py
python sample_19_corporate_actions_async.py

# Sample 20-23 (SDK >= 3.4.2)
# Sample 20 — Trading WS signature_encoding, lỗi chữ ký (không mạng, không cần config.json, không đặt lệnh)
python sample_20_trading_ws_signature.py
python sample_20_trading_ws_signature_async.py

# Sample 21 — Tải file OHLC Parquet vào thư mục tạm (gọi API thật, cần config.json)
python sample_21_ohlc_file_download.py
python sample_21_ohlc_file_download_async.py

# Sample 22 — subscribe_order_events_with_ack (Trading WS thật, chỉ đọc)
python sample_22_subscribe_with_ack.py
python sample_22_subscribe_with_ack_async.py

# Sample 23 — Topic filter dạng danh sách mã (hàm thuần, không mạng; chỉ bản đồng bộ)
python sample_23_topic_filter_list.py
```

### 2. .NET
```bash
cd dotnet

dotnet run -- 01    # Sample 01 — Xác thực & OTP
dotnet run -- 02    # Sample 02 — Chỉ số thị trường
dotnet run -- 03    # Sample 03 — Dữ liệu nến (OHLC)
dotnet run -- 04    # Sample 04 — Danh sách cổ phiếu
dotnet run -- 05    # Sample 05 — Số dư tài khoản
dotnet run -- 06    # Sample 06 — Đặt lệnh Limit
dotnet run -- 07    # Sample 07 — Đặt lệnh Market
dotnet run -- 08    # Sample 08 — Trạng thái lệnh
dotnet run -- 09    # Sample 09 — Hủy lệnh
dotnet run -- 10    # Sample 10 — WebSocket Thị trường
dotnet run -- 11    # Sample 11 — WebSocket Giao dịch
dotnet run -- 12    # Sample 12 — Chiến thuật MA Cross
dotnet run -- 13    # Sample 13 — Lệnh điều kiện FCO
dotnet run -- 14    # Sample 14 — Đặt/hủy lệnh hàng loạt (Batch)
dotnet run -- 15    # Sample 15 — Vị thế & sức mua (Positions, PPMMR)
dotnet run -- 16    # Sample 16 — WebSocket nâng cao
dotnet run -- 17    # Sample 17 — Trading WebSocket
dotnet run -- 18    # Sample 18 — Xử lý lỗi & rate limit
dotnet run -- 19    # Sample 19 — Sự kiện doanh nghiệp (Corporate actions)

# Sample 20-23 (SDK >= 3.4.2)
dotnet run -- 20    # Sample 20 — Trading WS SignatureEncoding, lỗi chữ ký (không mạng, không đặt lệnh)
dotnet run -- 21    # Sample 21 — Tải file OHLC Parquet vào thư mục tạm (gọi API thật, cần config.json)
dotnet run -- 22    # Sample 22 — subscribe-with-ack, Trading WS thật, chỉ đọc
dotnet run -- 23    # Sample 23 — Topic filter dạng danh sách mã (hàm thuần, không mạng)
```

### 3. Node.js
```bash
cd node
npm install

npm run sample:01   # Sample 01 — Xác thực & OTP
npm run sample:02   # Sample 02 — Chỉ số thị trường
npm run sample:03   # Sample 03 — Dữ liệu nến (OHLC)
npm run sample:04   # Sample 04 — Danh sách cổ phiếu
npm run sample:05   # Sample 05 — Số dư tài khoản
npm run sample:06   # Sample 06 — Đặt lệnh Limit
npm run sample:07   # Sample 07 — Đặt lệnh Market
npm run sample:08   # Sample 08 — Trạng thái lệnh
npm run sample:09   # Sample 09 — Hủy lệnh
npm run sample:10   # Sample 10 — WebSocket Thị trường
npm run sample:11   # Sample 11 — WebSocket Giao dịch
npm run sample:12   # Sample 12 — Chiến thuật MA Cross
npm run sample:13   # Sample 13 — Lệnh điều kiện FCO
npm run sample:14   # Sample 14 — Đặt/hủy lệnh hàng loạt (Batch)
npm run sample:15   # Sample 15 — Vị thế & sức mua (Positions, PPMMR)
npm run sample:16   # Sample 16 — WebSocket nâng cao
npm run sample:17   # Sample 17 — Trading WebSocket
npm run sample:18   # Sample 18 — Xử lý lỗi & rate limit
npm run sample:19   # Sample 19 — Sự kiện doanh nghiệp (Corporate actions)

# Sample 20-23 (SDK >= 3.4.2)
npm run sample:20   # Sample 20 — Chữ ký trading WebSocket 401006/401008/401013 (không mạng, không gửi lệnh)
npm run sample:21   # Sample 21 — Tải file OHLC Parquet vào thư mục tạm (gọi API thật, cần config.json)
npm run sample:22   # Sample 22 — subscribeOrderEventsWithAck (Trading WS thật, chỉ đọc)
npm run sample:23   # Sample 23 — Topic danh sách mã buildTopic/buildTopics (hàm thuần, không mạng)

# Hoặc chạy trực tiếp bằng Node:
node sample_01_auth.js
```

### 4. Go
```bash
cd go

go run sample_01_auth.go                # Sample 01 — Xác thực & OTP
go run sample_02_index_list.go          # Sample 02 — Chỉ số thị trường
go run sample_03_ohlc.go                # Sample 03 — Dữ liệu nến (OHLC)
go run sample_04_securities.go          # Sample 04 — Danh sách cổ phiếu
go run sample_05_balance.go             # Sample 05 — Số dư tài khoản
go run sample_06_limit_order.go         # Sample 06 — Đặt lệnh Limit
go run sample_07_market_order.go        # Sample 07 — Đặt lệnh Market
go run sample_08_order_status.go        # Sample 08 — Trạng thái lệnh
go run sample_09_cancel_order.go        # Sample 09 — Hủy lệnh
go run sample_10_websocket_data.go      # Sample 10 — WebSocket Thị trường
go run sample_11_websocket_trading.go   # Sample 11 — WebSocket Giao dịch
go run sample_12_ma_cross_auto_trade.go # Sample 12 — Chiến thuật MA Cross
go run sample_13_fco_order.go          # Sample 13 — Lệnh điều kiện FCO
go run sample_14_batch_orders.go        # Sample 14 — Đặt/hủy lệnh hàng loạt (Batch)
go run sample_15_positions_ppmmr.go     # Sample 15 — Vị thế & sức mua (Positions, PPMMR)
go run sample_16_streaming_advanced.go  # Sample 16 — WebSocket nâng cao
go run sample_17_trading_ws.go          # Sample 17 — Trading WebSocket
go run sample_18_error_handling.go      # Sample 18 — Xử lý lỗi & rate limit
go run sample_19_corporate_actions.go   # Sample 19 — Sự kiện doanh nghiệp (Corporate actions)

# Sample 20-23 (SDK >= 3.4.2)
go run sample_20_trading_ws_signature.go # Sample 20 — Chữ ký trading WebSocket, lỗi 401006/401008/401013 (không mạng, không đặt lệnh)
go run sample_21_ohlc_file_download.go  # Sample 21 — Tải file OHLC Parquet vào thư mục tạm (gọi API thật, cần config.json)
go run sample_22_subscribe_with_ack.go  # Sample 22 — SubscribeOrderEventsWithAck (Trading WS thật, chỉ đọc)
go run sample_23_topic_filter_list.go   # Sample 23 — Topic filter dạng danh sách mã (hàm thuần, không mạng)
```

---

## Luồng hoạt động chính

### Quy trình thủ công (Manual Flow)
Quy trình giao dịch thông qua các tương tác tuần tự của người dùng:
```
[Auth & Token Cache] ──> [Market Data Lookup] ──> [Account Balance Check] ──> [Place Order] ──> [Monitor Status / Cancel Order]
```

### Quy trình tự động (Algorithmic Trading Flow)
Luồng xử lý tự động liên tục được kiểm soát bởi chiến thuật giao dịch:
```
[Auth & Token Cache] ──> [Real-time/OHLC Feeds] ──> [Signal Generation] ──> [Risk Management Check] ──> [Execution (LO/MP)] ──> [Order Tracking]
```

---

## Lưu ý quan trọng
* **Cơ chế tái kết nối (Reconnect):** Các tệp mẫu WebSocket (`sample_10`, `sample_11`) tích hợp sẵn cơ chế Exponential Backoff để tự động thiết lập lại kết nối khi đường truyền mạng gặp sự cố ngắt quãng.
* **Thời gian hết hạn của token:** Access Token mặc định có thời hạn sử dụng hữu hạn. Sử dụng `auth_helper` sẽ giúp mã nguồn của bạn hoạt động ổn định trong thời gian dài mà không bị gián đoạn do lỗi hết hạn phiên làm việc.
* **SDK 3.3.0 — thời gian tính bằng mili giây:** mọi tham số thời gian của SDK đều có hậu tố `Ms`/`_ms` (ví dụ `timeout_ms=30_000`, `poll_interval_ms=5_000`). Tên cũ tính bằng giây đã bị xóa và sẽ báo lỗi.
* **Sample 14, 17 gửi lệnh thật:** các mẫu đặt lệnh dùng giá sàn (xa thị trường) để lệnh nằm chờ rồi hủy, nhưng vẫn là lệnh thật trên tài khoản đã cấu hình. Kiểm tra kỹ mã tài khoản, mã chứng khoán, giá và khối lượng trước khi chạy. Sample 14: Python, Go, .NET hỏi gõ `YES`; Node.js không hỏi, gửi lệnh ngay khi chạy. Sample 17: Python, Go hỏi gõ `YES`; Node.js mặc định chỉ đọc (chỉ gửi lệnh khi đặt `TRADING_WS_PLACE=1`) và không hỏi `YES` khi bật; .NET chỉ đọc.
* **Sample 01-19, 21 và 22 cần credential thật:** các mẫu này đọc `config.json` (hoặc config riêng của từng ngôn ngữ) và gọi API thật, nhiều mẫu đặt lệnh thật. Không chạy bằng tài khoản thật khi chưa được phép.
* **Sample 20 và 23 không dùng mạng:** không cần `config.json`, credential hay token. Sample 20 chỉ dùng frame lỗi giả (không ký, không private key, không gửi lệnh); sample 23 chỉ gọi hàm thuần. Sample 21 ghi file `.parquet` vào `<thư mục tạm>/ssi_ohlc` và không tự xóa; sample 22 chỉ đọc, không đặt lệnh.
* **Yêu cầu SDK >= 3.4.2 cho sample 20-23:** repo đã pin SDK 3.4.2 ở cả 4 ngôn ngữ:
  * **Python:** `python/requirements.txt` có `ssi-sdk==3.4.2` (`pip install -r requirements.txt`).
  * **Node.js:** `node/package.json` có dependency `"@ssi.developer/ssi-sdk": "3.4.2"`. `node/package-lock.json` hiện LỆCH `package.json` (còn trỏ `file:../../sdk/ssi-sdk-node`, 3.0.5): trước khi commit hoặc dùng `npm ci`, chạy `npm install --package-lock-only` (cần mạng/registry) để sinh lại lock; trước đó dùng `npm install`.
  * **Go:** `go/go.mod` có `require github.com/SSI-Securities-Inc/ssi-sdk-go/v3 v3.4.2` nhưng vẫn giữ dòng `replace` trỏ tới SDK local (`../../sdk/ssi-sdk-go`, sửa cho đúng bố cục thư mục trên máy bạn), nên bản thực sự được build là SDK local; pin này là danh nghĩa. Muốn dùng v3.4.2 từ module proxy: `go get github.com/SSI-Securities-Inc/ssi-sdk-go/v3@v3.4.2`, bỏ dòng `replace`, rồi `go mod tidy` (cần mạng).
  * **.NET:** `dotnet/FastConnectSamples.csproj` có `<PackageReference Include="SSIDeveloper.FastConnect.Sdk" Version="3.4.2" />`.
* **Sample 21 và 22 chưa được kiểm với server thật:** tài liệu SDK ghi tải file OHLC và subscribe-with-ack (3.4.2) chưa kiểm với server thật, và sample chưa có lần chạy thật trong repo này. Sample 20 và 23 không xác nhận được hành vi của server (chữ ký trading WS, việc server chấp nhận topic danh sách mã). Kiểm lại trên môi trường thử nghiệm (UAT) trước khi dùng production.
* **Sample 14-19 đã được đơn giản hóa:** mỗi sample một use case, các bước tuyến tính như sample 01-07; sample 20-23 viết cùng kiểu. Nhánh `ForbiddenError` (403) nằm ở sample 18.
* **Quản lý rủi ro:** Luôn sử dụng môi trường giả lập (UAT/Sandbox) trước khi chính thức áp dụng các mã nguồn tự động hóa giao dịch trên tài khoản thật.

