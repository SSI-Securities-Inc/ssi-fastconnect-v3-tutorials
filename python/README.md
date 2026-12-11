# FastConnect Python SDK Samples

Bộ sample minh họa 23 kịch bản sử dụng **SSI FastConnect Python SDK** (`ssi-sdk`). Hỗ trợ cả hai phiên bản **Synchronous (đồng bộ)** và **Asynchronous (bất đồng bộ)**.

**Yêu cầu SDK:** `ssi-sdk==3.4.2` (pin cứng trong `requirements.txt`; sample 20-23 yêu cầu tối thiểu 3.4.2). Cần Python >= 3.10.

**Cài SDK:** từ index gói mà tổ chức của bạn dùng (`PIP_INDEX_URL`), theo hướng dẫn của SDK:
```bash
pip install -r requirements.txt
# hoặc
pip install "ssi-sdk==3.4.2"
```

## 1. Cấu hình (`config.json` / `config.py`)

Tất cả sample trong thư mục Python tự động tải cấu hình từ tệp `config.json` ở thư mục gốc dự án (`../config.json`).

1. Tạo tệp `config.json` tại thư mục gốc dự án:
   ```bash
   cp ../config.example.json ../config.json
   ```
2. Điền các tham số API (`client_id`, `api_key`, `api_secret`, `private_key`, `equity_account`, `otp`) vào `config.json`.
3. Hoặc bạn có thể sửa trực tiếp trong `python/config.py`.

---

## 2. Hướng dẫn chạy từng Sample

### Chạy phiên bản Đồng bộ (Sync)
```bash
python sample_01_auth.py                # Sample 01 — Auth & OTP
python sample_02_index_list.py          # Sample 02 — Chỉ số thị trường
python sample_03_ohlc.py                # Sample 03 — Dữ liệu nến OHLC
python sample_04_securities.py          # Sample 04 — Danh sách cổ phiếu
python sample_05_balance.py             # Sample 05 — Số dư tài khoản
python sample_06_limit_order.py         # Sample 06 — Đặt lệnh Limit
python sample_07_market_order.py        # Sample 07 — Đặt lệnh Market
python sample_08_order_status.py        # Sample 08 — Trạng thái lệnh
python sample_09_cancel_order.py        # Sample 09 — Hủy lệnh
python sample_10_websocket_data.py      # Sample 10 — WebSocket Thị trường
python sample_11_websocket_trading.py   # Sample 11 — WebSocket Giao dịch
python sample_12_ma_cross_auto_trade.py # Sample 12 — Chiến thuật MA Cross
python sample_13_fco_order.py          # Sample 13 — Lệnh điều kiện FCO
python sample_14_batch_orders.py       # Sample 14 — Đặt/hủy nhiều lệnh (batch)
python sample_15_positions_ppmmr.py    # Sample 15 — Vị thế T1/T2, PPMMR
python sample_16_streaming_advanced.py # Sample 16 — Quản lý subscription (board, index)
python sample_17_trading_ws.py         # Sample 17 — Trading WebSocket
python sample_18_error_handling.py     # Sample 18 — Xử lý lỗi
python sample_19_corporate_actions.py  # Sample 19 — Sự kiện doanh nghiệp (corporate actions)
python sample_20_trading_ws_signature.py # Sample 20 — Trading WS signature_encoding, lỗi chữ ký (không mạng, không cần config.json, không đặt lệnh)
python sample_21_ohlc_file_download.py # Sample 21 — Tải file OHLC download_ohlc_* (gọi API thật, ghi vào thư mục tạm)
python sample_22_subscribe_with_ack.py # Sample 22 — subscribe_order_events_with_ack (Trading WS thật, chỉ đọc)
python sample_23_topic_filter_list.py  # Sample 23 — Topic filter dạng danh sách mã (hàm thuần, chỉ có bản sync)
```

### Chạy phiên bản Bất đồng bộ (Async)
```bash
python sample_01_auth_async.py
python sample_02_index_list_async.py
python sample_03_ohlc_async.py
python sample_04_securities_async.py
python sample_05_balance_async.py
python sample_06_limit_order_async.py
python sample_07_market_order_async.py
python sample_08_order_status_async.py
python sample_09_cancel_order_async.py
python sample_10_websocket_data_async.py
python sample_11_websocket_trading_async.py
python sample_12_ma_cross_auto_trade_async.py
python sample_13_fco_order_async.py
python sample_14_batch_orders_async.py
python sample_15_positions_ppmmr_async.py
python sample_16_streaming_advanced_async.py
python sample_17_trading_ws_async.py
python sample_18_error_handling_async.py
python sample_19_corporate_actions_async.py
python sample_20_trading_ws_signature_async.py
python sample_21_ohlc_file_download_async.py
python sample_22_subscribe_with_ack_async.py
```

Sample 23 chỉ có bản sync (chỉ gọi hàm thuần, không có I/O để chạy async).

**Sample 20 và 23 không dùng mạng và không cần `config.json`.** Sample 21 và 22 gọi API thật (cần `config.json`; sample 22 cần token có scope trading WebSocket và `equity_account`); cả hai chưa kiểm với server thật.

---

## auth_helper — Tái sử dụng token (Token Cache)
**Mục tiêu:** Tránh authenticate lại mỗi lần chạy script bằng cách cache token xuống file.

**Luồng xử lý code:**
1. Load token từ file `token_cache.json` (nếu có).
2. Nếu chưa có → gọi quy trình Request OTP & Authenticate lần đầu và lưu token xuống file.
3. Nếu token hết hạn → gọi `refresh()` và lưu token mới.
4. Nếu token còn hạn → dùng trực tiếp, không gọi API.
5. Cả hai phiên bản sync (`ensure_auth`) và async (`ensure_auth_async`) đều được hỗ trợ.

**File:** `python/auth_helper.py`

---

## helpers — Tiện ích dùng chung
**Mục tiêu:** Gom các hàm nhỏ mà mọi sample cần từ SDK 3.3.0.

- `enum_value(x)`: các trường enum (`Account.account_type`, `Order.side/order_type/status`...) có thể là enum, `str` (giá trị server mới mà SDK chưa biết) hoặc `None`. Hàm này lấy chuỗi hiển thị an toàn cho cả 3 trường hợp.
- `mask_account(account_no)`: che số tài khoản khi in, chỉ giữ 3 ký tự cuối.
- `require_account(account_no)`: dừng ngay (fail fast) nếu `config.json` thiếu `equity_account`.
- `confirm_real_orders(what)`: cảnh báo lệnh THẬT và bắt gõ `YES` mới chạy tiếp.

`config.py` còn đọc thêm `derivative_account` (`DERIVATIVE_ACCOUNT_NO`) cho sample 15.

**File:** `python/helpers.py` · `python/config.py`

---

## Sample 1 — Xác thực, Yêu cầu & Xác thực OTP (Request OTP & Verify OTP / Smart OTP)
**Mục tiêu:** Đăng nhập, yêu cầu/xác thực mã OTP (SMS/Email hoặc Smart OTP Push Notification) và lấy token cho toàn bộ API call sau đó.

**Luồng xử lý code:**
1. Tạo `Config` → `Auth` → gọi `ensure_auth(auth, otp=...)`.
2. `ensure_auth` load token từ cache, refresh nếu hết hạn.
3. Nếu chưa có token hợp lệ:
   - Gọi `request_otp()` gửi yêu cầu mã OTP (SMS/Email/Smart OTP Push).
   - Nếu tài khoản dùng Smart OTP Push Notification: Nhận `transactionId` từ response và gọi `ensure_authenticated(transaction_id=...)` để SDK tự động Polling chờ người dùng bấm Approve trên ứng dụng di động SSI.
   - Nếu tài khoản dùng mã OTP 6 số: Nhập mã OTP và gọi `authenticate(otp=...)`.
4. Auth service trả về `accessToken`, `refreshToken`, `expiresIn` và lưu vào `token_cache.json`.
5. Mọi request sau đó gắn `Authorization: Bearer <accessToken>`.
6. Tự động kiểm tra token bằng cách gọi API lấy danh sách tài khoản.

**File:** `python/sample_01_auth.py` · `python/sample_01_auth_async.py`

**Thành phần kết nối:** Client App → Auth API → `token_cache.json`.

---

## Sample 2 — Lấy danh sách chỉ số thị trường (Index)
**Mục tiêu:** Hiển thị VN-Index, HNX-Index… trên dashboard.

**Luồng xử lý code:**
1. Client gọi endpoint `indexList` với filter (`exchange`, `limit`, `view`).
2. API trả về danh sách chỉ số và dữ liệu giá hiện tại.
3. Code map dữ liệu sang model hiển thị UI.
4. Lấy summary chi tiết cho một chỉ số cụ thể (`get_index_summary`).
5. Lọc chỉ số theo sàn (`get_indexes_by_board`).

**File:** `python/sample_02_index_list.py` · `python/sample_02_index_list_async.py`

**Thành phần kết nối:** UI Dashboard → Market Data API (Index) → Cache State.

---

## Sample 3 — Lấy dữ liệu K-line (OHLC)
**Mục tiêu:** Cung cấp dữ liệu nến cho biểu đồ và phân tích kỹ thuật.

**Luồng xử lý code:**
1. Client gửi `symbol`, `interval`, `startTime`, `endTime`.
2. API trả về mảng OHLCV theo mốc thời gian.
3. Code chuẩn hóa dữ liệu (time/open/high/low/close/volume).
4. Hỗ trợ nhiều timeframe: 1m, 3m, 5m, 15m, 1h, 1d (intraday & historical).
5. Nếu lịch sử dài thì lặp theo paging/window thời gian.

**File:** `python/sample_03_ohlc.py` · `python/sample_03_ohlc_async.py`

**Thành phần kết nối:** Chart/Strategy Module → Market Data API (OHLC) → Chart Engine.

---

## Sample 4 — Lấy danh sách cổ phiếu theo sàn
**Mục tiêu:** Tạo watchlist/screener theo tiêu chí thị trường.

**Luồng xử lý code:**
1. Client gọi `get_securities_info` theo `symbol` hoặc `get_securities_info_by_board`.
2. API trả về danh sách mã + thông tin giao dịch cơ bản.
3. Lấy summary giá hiện tại qua `get_securities_summary`.
4. Lấy lịch sử summary qua `get_securities_summary_historical`.
5. Khi user chọn mã, chuyển sang luồng xem chi tiết/đặt lệnh.

**File:** `python/sample_04_securities.py` · `python/sample_04_securities_async.py`

**Thành phần kết nối:** Screener → Market Data API (Securities) → Watchlist State.

---

## Sample 5 — Lấy số dư tài khoản (Account Balance)
**Mục tiêu:** Kiểm tra khả năng giao dịch trước khi đặt lệnh.

**Luồng xử lý code:**
1. Client gọi `get_equity_balance` hoặc `get_derivative_balance` theo `accountNo`.
2. API trả về `available`, `onHold`, `limits`, `settlement`.
3. Code tính khả năng mua/bán thực tế theo nghiệp vụ.
4. Nếu không đủ điều kiện thì chặn thao tác đặt lệnh.
5. Nếu đủ điều kiện thì cho phép đi tiếp sang order flow.

**File:** `python/sample_05_balance.py` · `python/sample_05_balance_async.py`

**Thành phần kết nối:** Trading Service → Account API → Validation Rule Engine.

---

## Sample 6 — Đặt lệnh Limit
**Mục tiêu:** Đặt lệnh mua/bán tại mức giá chỉ định.

**Luồng xử lý code:**
1. Client tạo payload order (`symbol`, `side`, `quantity`, `price`).
2. Gọi `place_limit_order` với `OrderType.LO`.
3. Gửi request tới Trading Orders API.
4. API trả về `orderId` và trạng thái ban đầu (`PENDING`).
5. Code lưu `orderId` để theo dõi khớp lệnh.

**File:** `python/sample_06_limit_order.py` · `python/sample_06_limit_order_async.py`

**Thành phần kết nối:** Order → Trading API (Create Order) → Order Tracking.

---

## Sample 7 — Đặt lệnh Market
**Mục tiêu:** Khớp lệnh nhanh theo giá thị trường hiện tại.

**Luồng xử lý code:**
1. Client tạo order `MARKET` qua `place_market_order` (không truyền `price`).
2. Gửi request tới Trading Orders API.
3. Hệ thống match theo thanh khoản thị trường tại thời điểm gửi.
4. API trả về trạng thái khớp (`FILLED` hoặc `PARTIALLY_FILLED`).
5. Code cập nhật ngay danh mục/số dư tạm tính.

**File:** `python/sample_07_market_order.py` · `python/sample_07_market_order_async.py`

**Thành phần kết nối:** Quick Trade → Trading Matching Engine (qua API) → Portfolio.

---

## Sample 8 — Kiểm tra trạng thái lệnh
**Mục tiêu:** Theo dõi tiến trình khớp của một lệnh cụ thể.

**Luồng xử lý code:**
1. Client gọi `get_today_orders` hoặc `get_historical_orders` theo `accountNo`.
2. API trả về `status`, `filledQuantity`, `fills`.
3. Code đối chiếu lượng còn lại và trạng thái hiện tại.
4. Nếu chưa hoàn tất thì tiếp tục polling chu kỳ ngắn.
5. Khi `FILLED/CANCELLED/REJECTED` thì đóng vòng theo dõi.

**File:** `python/sample_08_order_status.py` · `python/sample_08_order_status_async.py`

**Thành phần kết nối:** Order Monitor Service → Trading API (Order Detail) → Execution.

---

## Sample 9 — Hủy lệnh
**Mục tiêu:** Dừng phần khối lượng chưa khớp của lệnh đang mở.

**Luồng xử lý code:**
1. User bấm hủy trên lệnh đang `PENDING/PARTIALLY_FILLED`.
2. Client gọi `cancel_order` kèm `clientRequestId` hoặc `cancel_order_by_order_id`.
3. API xác thực quyền và trạng thái lệnh hiện tại.
4. Nếu hợp lệ, hệ thống cập nhật `CANCELLED` cho phần chưa khớp.
5. Code đồng bộ lại sổ lệnh và số lượng còn treo.

**File:** `python/sample_09_cancel_order.py` · `python/sample_09_cancel_order_async.py`

**Thành phần kết nối:** Open Orders → Trading API (Cancel Order) → Order Book State.

---

## Sample 10 — WebSocket dữ liệu thị trường real-time
**Mục tiêu:** Nhận tick data (giá khớp, bảng giá, room nước ngoài) tức thời.

**Luồng xử lý code:**
1. Client mở kết nối WebSocket bằng token hợp lệ (không cần OTP).
2. Subscribe stream theo symbol (`subscribe_symbol`) và index (`subscribe_index`).
3. Server push event khi có giao dịch mới hoặc bảng giá thay đổi.
4. Callback `on_data` phân loại message: `TradeMessage`, `QuoteMessage`, `ForeignRoomMessage`.
5. Khi mất kết nối, chạy cơ chế reconnect exponential backoff.

**File:** `python/sample_10_websocket_data.py` · `python/sample_10_websocket_data_async.py`

**Thành phần kết nối:** Client ↔ Streaming API ↔ Market Data Event.

---

## Sample 11 — WebSocket trading real-time (trạng thái lệnh & danh mục)
**Mục tiêu:** Nhận cập nhật tức thời về lệnh khớp và danh mục tài khoản.

**Luồng xử lý code:**
1. Client mở kết nối WebSocket bằng token hợp lệ (cần OTP).
2. Subscribe stream lệnh (`subscribe_order_status`) và danh mục (`subscribe_portfolio`) theo `accountNo`.
3. Server push event khi trạng thái lệnh hoặc danh mục thay đổi.
4. Callback `on_trading` phân loại message: `OrderStatusMessage`, `PortfolioMessage`.
5. Khi mất kết nối, chạy cơ chế reconnect exponential backoff.

**File:** `python/sample_11_websocket_trading.py` · `python/sample_11_websocket_trading_async.py`

**Thành phần kết nối:** Client ↔ Streaming API ↔ Trading Event.

---

## Sample 12 — MA Cross Signal + Auto Place & Monitor
**Mục tiêu:** Tự động giao dịch khi MA5 cắt MA10.

**Luồng xử lý code:**
1. Lấy OHLC theo chu kỳ để tính MA(5), MA(10).
2. Kiểm tra điều kiện giao cắt tại nến hiện tại so với nến trước.
3. Có tín hiệu thì kiểm tra balance/risk rule trước khi vào lệnh.
4. Tự động đặt lệnh (thường MARKET để ưu tiên khớp nhanh).
5. Theo dõi trạng thái đến khi `FILLED`, timeout thì hủy lệnh.
6. Ghi log kết quả giao dịch và tính P&L cơ bản.

**File:** `python/sample_12_ma_cross_auto_trade.py` · `python/sample_12_ma_cross_auto_trade_async.py`

**Thành phần kết nối:** Strategy → Market Data API → Account API → Trading API → Monitor/Logger.

---

## Sample 13 — Đặt Lệnh Điều Kiện (FCO)
**Mục tiêu:** Đặt và quản lý các loại lệnh điều kiện nâng cao (Fast Conditional Orders).

**Luồng xử lý code:**
1. Khởi tạo `Trading` service từ `Auth` đã xác thực.
2. Đặt các loại lệnh FCO: `place_fco_gtd`, `place_fco_stop`, `place_fco_stop_limit`, `place_fco_trailing_stop`, `place_fco_trailing_stop_limit`, `place_fco_oco`, `place_fco_bull_bear`.
3. Truy vấn danh sách lệnh điều kiện qua `get_fco_by_account_no`.
4. Hủy lệnh điều kiện FCO qua `cancel_fco(fco_id)`.

**File:** `python/sample_13_fco_order.py` · `python/sample_13_fco_order_async.py`

**Thành phần kết nối:** Client App → Trading API (FCO Endpoints).

---

## Cập nhật SDK 3.3.0 ở các sample cũ
- **Mọi thời gian tính bằng mili-giây** (`*_ms`): `wait(timeout_ms=...)`, `ping(interval_ms=...)`, `poll_interval_ms`, `poll_max_retries`. Tên cũ báo `TypeError`.
- **Sample 03:** thêm `get_ohlc_all` (tự phân trang) và `iter_ohlc` (đọc dần). Nến tuần/tháng KHÔNG được hỗ trợ (lỗi 400210): `get_ohlc_1week_historical` / `get_ohlc_1month_historical` raise `ValidationError` ngay phía client.
- **Sample 05:** hiển thị `purchasing_power` (thay `purchase_power` đã deprecated; có thể `None` với tài khoản phái sinh) và KL chờ về T1/T2 mua/bán của vị thế.
- **Sample 10/11:** `subscribe_index(["VN30"])` nhận dữ liệu CÁC MÃ THÀNH PHẦN; muốn tick của chính chỉ số dùng `subscribe_index_ticks` (`IndexTickMessage`). Thêm `OrderMatchMessage`; `PortfolioMessage` chỉ có với tài khoản phái sinh và không còn `total_asset/cash_balance/stock_value`.
- **Sample 13:** ngày FCO tính theo hôm nay (tối đa 31 ngày), thêm `get_fco_status_history` và tham số OTP `code` tùy chọn cho lệnh/hủy FCO.
- Các trường enum có thể là `str` hoặc `None`: dùng `helpers.enum_value`.

---

## Sample 14 — Đặt / Hủy Nhiều Lệnh (Batch Orders)
**Mục tiêu:** Đặt 3 lệnh LO mua SSI tại giá sàn trong MỘT request đã ký RSA, đọc kết quả từng lệnh rồi hủy cả lô. Gửi lệnh THẬT.

**Luồng xử lý code:**
1. Cảnh báo lệnh thật, yêu cầu gõ `YES`. Lệnh là LO MUA tại giá sàn (xa thị trường, chỉ nằm chờ).
2. Lấy giá sàn SSI từ master data.
3. Dựng 3 lệnh LO mua, mỗi lệnh có `client_request_id` riêng (tối đa 20 ký tự) làm khóa idempotency.
4. `place_batch_orders` → đọc kết quả từng lệnh (`success`, `order_id`, `error_code`, `error_message`).
5. `cancel_batch_orders` các lệnh đặt thành công (mỗi item chỉ có MỘT trong `order_id` / `client_request_id`).

**Lưu ý:** tối đa `Config.max_batch_orders` lệnh mỗi batch (mặc định 20), SDK tự từ chối lô lớn hơn. 1 lệnh sai có thể làm cả batch bị từ chối; SDK không tự retry. `client_request_id` đã dùng trong ngày gây `DuplicateRequestError` (409): lệnh gốc có thể đang nằm trên sàn, kiểm tra sổ lệnh trước khi làm gì thêm. Nếu dừng giữa chừng sau khi đã đặt, vào sổ lệnh hủy tay.

**File:** `python/sample_14_batch_orders.py` · `python/sample_14_batch_orders_async.py`

**Thành phần kết nối:** Client App → Market Data API (giá sàn) → Trading API (batch).

---

## Sample 15 — Vị thế và PPMMR
**Mục tiêu:** Đọc vị thế T1/T2 và sức mua / margin (PPMMR). Chỉ đọc, không đặt lệnh.

**Luồng xử lý code:**
1. `get_equity_positions`: số lượng, bán được, giá vốn, `t1/t2_buy_quantity` và `t1/t2_sell_quantity`.
2. `get_equity_ppmmr`: `purchasing_power`, `margin_ratio`, `buy_t0/t1/t2`, `sell_t0/t1/t2`.
3. Nếu có `derivative_account` trong `config.json`: `get_derivative_positions` và `get_derivative_ppmmr`.

**Lưu ý:** `t1/t2_buy_quantity`, `t1/t2_sell_quantity` là KHỐI LƯỢNG cổ phiếu chờ về; `buy_t0/t1/t2`, `sell_t0/t1/t2` của PPMMR là SỐ TIỀN (VND). `purchasing_power` thay cho `purchase_power` (deprecated).

**File:** `python/sample_15_positions_ppmmr.py` · `python/sample_15_positions_ppmmr_async.py`

---

## Sample 16 — Quản lý subscription trên một kết nối streaming
**Mục tiêu:** Theo dõi kết nối, subscribe cả sàn (board) và rổ chỉ số, xem server đang giữ topic nào rồi hủy. Chỉ dữ liệu thị trường, không cần OTP hay tài khoản.

**Luồng xử lý code:**
1. Gắn `on_connection` (`connected` / `reconnected` / `disconnected` / `failed`) và `on_data` TRƯỚC khi `connect`.
2. `connect`, đọc `is_connected`, `reconnect_count`, `last_error`.
3. `subscribe_board([Board.HNX])` và `subscribe_index(["VN30"])`.
4. `wait(timeout_ms=30_000)`, chỉ đếm message.
5. `list_subscription`.
6. `unsubscribe_board`, rồi `unsubscribe_all`.

Callback chạy trên thread/task của SDK nên sample chỉ đếm message, không in từng message.

**File:** `python/sample_16_streaming_advanced.py` · `python/sample_16_streaming_advanced_async.py`

---

## Sample 17 — Trading WebSocket
**Mục tiêu:** Đặt rồi hủy 1 lệnh LO mua SSI qua WebSocket trading thay vì REST, sau đó xem vị thế và sổ lệnh. Gửi lệnh THẬT.

**Lưu ý:** `trading_ws` / `async_trading_ws` import trực tiếp từ `ssi_sdk`; `Trading`/`Stream` không tự kết nối trading WebSocket. Token cần scope `tradingws:*`, thiếu scope server trả 403.

**Luồng xử lý code:**
1. Cảnh báo lệnh thật, yêu cầu gõ `YES`.
2. Lấy giá sàn SSI từ master data.
3. Kết nối `trading_ws(auth)` / `async_trading_ws(auth)`.
4. `place_order` (LO MUA 100 SSI tại giá sàn, nhận ack `PD`), chờ 2 giây, `cancel_order` (cần `order_id` trong ack; thiếu thì bỏ qua bước hủy và in cảnh báo).
5. `query_position` và `query_order_book` (`from_date`/`to_date` = hôm nay, dạng `YYYY/MM/DD`; chỉ in status và số phần tử).
6. Bắt `TradingWSError` (`status`, `error_code`, `server_message`); luôn `close()`.

**File:** `python/sample_17_trading_ws.py` · `python/sample_17_trading_ws_async.py`

---

## Sample 18 — Xử lý lỗi
**Mục tiêu:** Bắt đúng loại exception của SDK khi gọi API đọc (market data) và đọc `retry_after_ms`. Không đặt lệnh, không gọi endpoint tài khoản.

**Luồng xử lý code:**
1. `get_master_data()`: một API đọc hợp lệ.
2. `get_corporate_actions(language="xx")`: `language` ngoài `"vn"`/`"en"` bị SDK từ chối tại client (`ValidationError`, chưa gửi request).
3. Một khối `try/except`, lớp con trước lớp cha: `RateLimitError` (đọc `retry_after_ms`), `ValidationError`, `ForbiddenError` (403, con của `AuthenticationError` nên đứng trước), `AuthenticationError`, `APIError`, `SSIError`.
4. Chỉ in message / code / status, không in `headers`, `response_body`, cấu hình hay token.

**Lưu ý:** SDK tự chờ `Retry-After` và thử lại GET tối đa 3 lần; `RateLimitError` tới được code nghĩa là SDK đã bỏ cuộc, hãy đọc `retry_after_ms`, chờ rồi chạy lại. Lệnh đặt/hủy không bao giờ được SDK tự retry; `DuplicateRequestError` (409) nghĩa là lệnh gốc có thể đang nằm trên sàn, tra sổ lệnh, đừng gửi lại.

**File:** `python/sample_18_error_handling.py` · `python/sample_18_error_handling_async.py`

---

## Sample 19 — Sự kiện doanh nghiệp (Corporate actions)
**Mục tiêu:** Xem cổ tức, cổ phiếu thưởng, quyền mua của các mã. Chỉ đọc dữ liệu, không đặt lệnh.

**Lưu ý:** SDK tự lấy hết các trang. Mọi trường là chuỗi đúng như server gửi: ngày dạng `YYYY/MM/DD`, `ratio` không được parse, trường server để trống là `""`. Ngày truyền vào phải đúng dạng `YYYY/MM/DD`; mỗi lần gọi `get_corporate_actions_historical` chỉ được tối đa 5 ngày.

**Luồng xử lý code:**
1. `get_corporate_actions()`: sự kiện của hôm nay (theo ngày máy bạn).
2. `get_corporate_actions_historical(from_date, to_date)`: 5 ngày gần nhất.
3. Lọc `symbol="SSI"`, `language="en"`.

Mỗi bước in tổng số sự kiện và tối đa 5 dòng đầu.

**File:** `python/sample_19_corporate_actions.py` · `python/sample_19_corporate_actions_async.py`

---

## Sample 20 — Trading WebSocket: `signature_encoding` và lỗi chữ ký
**Mục tiêu:** Hiểu `signature_encoding` (`"auto"` mặc định = ký hex, `"hex"`, `"base64"`) và xử lý an toàn lỗi 401006 / 401008 / 401013. Không kết nối, không ký, không đặt/hủy lệnh, không cần `config.json`.

**Luồng xử lý code:**
1. In 3 giá trị `signature_encoding` hợp lệ.
2. Dựng frame lỗi giả 401006 / 401008 / 401013, đưa qua `unwrap()` để SDK ném `TradingWSError`, rồi in `status` / `error_code` / tên `ServerErrorCode` / `server_message`.
3. Phân biệt lỗi 429 (không phải lỗi chữ ký) và xem gợi ý khi đang dùng `"base64"`.
4. In 4 hướng xử lý an toàn: không tự gửi lại; tra sổ lệnh (`query_order_book` với `from_date`/`to_date`) trước khi đặt lại; kiểm `private_key` đúng với API key; nếu đang `"base64"` thì chuyển về `"auto"`/`"hex"`.

Lệnh thật qua trading WebSocket do người có thẩm quyền duyệt: xem **sample 17** (luồng đặt lệnh thật, có cổng xác nhận gõ `YES`).

**File:** `python/sample_20_trading_ws_signature.py` · `python/sample_20_trading_ws_signature_async.py`

---

## Sample 21 — Tải file OHLC (`download_ohlc_by_date` / `download_ohlc_daily_history`)
**Mục tiêu:** Tải lịch sử OHLC dạng file Parquet về đĩa (khác `get_ohlc_*` trả dữ liệu trong bộ nhớ). Gọi API thật: cần `config.json` và token (dữ liệu thị trường, không cần OTP). File ghi vào `<thư mục tạm>/ssi_ohlc` và không tự xóa.

**Luồng xử lý code:**
1. 1m, một ngày (`2025/12/01` là Thứ Hai, file phủ cả tuần).
2. 15m, một ngày (`2025/11/20`, file phủ cả tháng).
3. Gọi lại bước 1: `already_existed=True`, không tải lại (muốn tải mới: `overwrite=True`).
4. `download_ohlc_daily_history`: toàn bộ lịch sử nến ngày, file `SSI.parquet`, `period_start`/`period_end` là `None`.

Mỗi bước in tên file, kỳ phủ, kích thước và `already_existed`; không có dữ liệu thì in "Không có dữ liệu".

**Lưu ý:** timeframe chỉ 1m / 15m; ngày dạng `YYYY/MM/DD`, không ở tương lai, sai thì `ValidationError`. SDK không đọc Parquet (tự đọc bằng pandas/pyarrow nếu cần). Chưa kiểm với server thật (SDK ghi nhận như vậy); ngày và mã mẫu chưa xác nhận có dữ liệu.

**File:** `python/sample_21_ohlc_file_download.py` · `python/sample_21_ohlc_file_download_async.py`

---

## Sample 22 — `subscribe_order_events_with_ack`
**Mục tiêu:** `subscribe` thường chỉ gửi frame, không biết server nhận hay từ chối; bản `*_with_ack` chờ ack và trả `SubscribeAckResult`. Kết nối Trading WebSocket thật, chỉ đọc, KHÔNG đặt lệnh. Cần `config.json`, `equity_account` và token có scope trading WS (như sample 17).

**Luồng xử lý code:**
1. `trading_ws(auth)`.
2. `subscribe_order_events_with_ack(account)`, chờ ack.
3. In `status`, `subscribed`, `partial`, `rejected`, `unparsed` (cảnh báo nếu `partial` hoặc `unparsed`).
4. `unsubscribe_all_events` và `close()` (trong `finally`).

**Lưu ý:** khi lỗi chỉ in loại lỗi + `status`/`error_code`, không in `server_message` hay topic (topic chứa số tài khoản); không tự retry khi timeout vì chưa rõ server đã nhận chưa. Chưa kiểm với server thật.

**File:** `python/sample_22_subscribe_with_ack.py` · `python/sample_22_subscribe_with_ack_async.py`

---

## Sample 23 — Topic filter dạng danh sách mã (`build_topic` / `build_topics`)
**Mục tiêu:** `trade.SSI-VND-HPG@tick` là DANH SÁCH 3 mã, không phải khoảng theo thứ tự chữ cái. Dựng chuỗi topic bằng `ssi_sdk.utils.topic`. Hàm thuần, không mạng, không cần `config.json`. Chỉ có bản sync.

**Luồng xử lý code:**
1. `build_topic("trade", "SSI-VND-HPG", "tick")` và bản chữ thường (được viết hoa).
2. `build_topics("quote", [...])`: mỗi mã một topic.
3. `build_topic("trade", "VN30", "*")`: rổ chỉ số.
4. `"SSI,VND"` (dấu phẩy) bị `ValidationError`.

Quy tắc (tối đa 100 mã khác nhau mỗi topic, mỗi mã 1-64 ký tự chữ/số/`_`) chỉ ghi trong docstring của sample, không có code kiểm.

**Lưu ý:** `build_topic`/`build_topics` nằm trong module `ssi_sdk.utils.topic`; CHANGELOG của SDK có nhắc module này (và `build_topics`), còn README/AGENT.md của SDK chưa mô tả chữ ký hàm. Chưa kiểm việc server thật chấp nhận topic dạng danh sách.

**File:** `python/sample_23_topic_filter_list.py`

---

## Cập nhật SDK 3.4.2
- **Yêu cầu:** `ssi-sdk==3.4.2`, pin trong `requirements.txt` (`pip install -r requirements.txt`). Sample 20-23 yêu cầu tối thiểu 3.4.2.
- **Thay đổi mặc định ảnh hưởng code cũ:** (1) REST GET tự retry tối đa 3 lần khi 502/503/504, lỗi kết nối, timeout; (2) Data API fail-closed, body có `code` lỗi → `APIError` dù `data` rỗng; (3) `Position.equity`/`Position.derivative` không bao giờ `None`.
- **Trading WebSocket:** (1) `signature_encoding="auto"` ký hex ngay từ lệnh đầu; server từ chối chữ ký (401006/401008/401013) → `TradingWSError` ngay, lệnh không được gửi lại (sample 20); (2) `query_order_book` bắt buộc `from_date` và `to_date` (`YYYY/MM/DD`), thiếu → `ValidationError` trước khi gửi.
- **Sample 17 đã cập nhật cho 3.4.2:** bước `query_order_book` truyền `from_date`/`to_date` (hôm nay, dạng `YYYY/MM/DD`) ở cả bản sync và async.
- **Sample 20-23:** ký hiệu `signature_encoding` (20, không mạng); tải file OHLC `download_ohlc_*` (21; đã gỡ `download_ohlc_1minute`/`download_ohlc_1day`; CHANGELOG của SDK ghi chưa kiểm với server thật); `subscribe_order_events_with_ack` / `SubscribeAckResult` (22, Trading WS thật, chưa kiểm với server thật); topic filter dạng danh sách mã (23, hàm thuần).
- **Mục nhỏ khác** (theo CHANGELOG, chưa có sample riêng): `ForbiddenError` (403); `fco_order_book(fco_id, page_index, page_size)`; stream sync gửi ping 20 s và coi mất kết nối nếu không có pong trong 10 s; `CloseInfo`/`on_close`; các trường `*_raw` và cờ `has_*` của `EquityAccountBalance`.

---

- **Manual flow:** Auth (token cache) → Market Data → Account Check → Place Order → Track/Cancel → Realtime Update.
- **Auto flow:** Auth (token cache) → OHLC/Indicator → Signal Engine → Risk Check → Auto Order → Monitor → P&L Logging.
 