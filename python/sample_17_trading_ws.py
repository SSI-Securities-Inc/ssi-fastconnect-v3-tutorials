"""
Sample 17 — Trading WebSocket: đặt rồi hủy một lệnh LO, xem vị thế và sổ lệnh
===============================================================================
CẢNH BÁO: gửi lệnh THẬT (LO MUA 100 SSI tại GIÁ SÀN, xa thị trường, hủy sau 2 giây), cần gõ YES.
Token cần scope tradingws:order:post / :delete, tradingws:position:get, tradingws:orderBook:get
(thiếu scope: server trả 403).

Luồng:
  1. Lấy giá sàn của SSI từ master data
  2. Kết nối trading_ws(auth) (cùng token và private key với REST)
  3. place_order (LO mua tại giá sàn) → ack trạng thái PD
  4. Chờ 2 giây rồi cancel_order
  5. query_position, query_order_book (chỉ in status và số phần tử)
Ack PD là đang chờ xử lý; kết quả thật xem sổ lệnh hoặc sự kiện lệnh (sample 11).
"""

import time
import uuid
from datetime import date
from decimal import Decimal

from ssi_sdk import Auth, Data, TradingWSError, trading_ws
from ssi_sdk.enums import OrderSide, OrderType
from auth_helper import ensure_auth
from helpers import confirm_real_orders, enum_value, mask_account, require_account
from config import config, ACCOUNT_NO, OTP

SYMBOL = "SSI"

require_account(ACCOUNT_NO)
confirm_real_orders(f"1 lệnh LO mua {SYMBOL} qua trading WebSocket")

with Auth(config) as auth:
    ensure_auth(auth, otp=OTP)

    # --- Bước 1: Giá sàn (đặt lệnh nằm chờ, xa thị trường) ---
    with Data(auth) as data:
        master = next((m for m in data.market_data.get_master_data() if m.symbol == SYMBOL), None)
    if master is None or master.floor <= 0:
        raise SystemExit(f"Không có giá sàn của {SYMBOL}, dừng để an toàn.")
    floor_price = Decimal(str(master.floor))
    print(f"Giá sàn {SYMBOL}: {floor_price}")

    # --- Bước 2: Kết nối (service không có context manager, đóng bằng close()) ---
    ws = trading_ws(auth)
    print(f"Đã kết nối trading WebSocket, tài khoản {mask_account(ACCOUNT_NO)}")

    try:
        # --- Bước 3: Đặt lệnh LO mua tại giá sàn ---
        ack = ws.place_order(
            account_no=ACCOUNT_NO,
            symbol=SYMBOL,
            side=OrderSide.BUY,
            quantity=100,
            price=floor_price,
            order_type=OrderType.LO,
            client_request_id=f"ws{uuid.uuid4().hex[:12]}",  # <= 20 ký tự
        )
        print(f"Ack đặt lệnh: orderId={ack.order_id} status={enum_value(ack.status)}")

        # --- Bước 4: Chờ 2 giây rồi hủy (cần order_id; thiếu thì bỏ qua, hủy thủ công) ---
        if ack.order_id:
            time.sleep(2)
            cancel = ws.cancel_order(account_no=ACCOUNT_NO, order_id=ack.order_id)
            print(f"Ack hủy lệnh: status={enum_value(cancel.status)}")
        else:
            print("Cảnh báo: không có order_id, kiểm tra sổ lệnh và hủy thủ công nếu lệnh còn mở.")

        # --- Bước 5: Vị thế và sổ lệnh ---
        pos = ws.query_position(ACCOUNT_NO, query_summary=True)
        print(f"Vị thế: status={pos.status}, {len(pos.result or [])} phần tử")

        today = date.today().strftime("%Y/%m/%d")  # from_date/to_date bắt buộc, dạng YYYY/MM/DD
        book = ws.query_order_book(ACCOUNT_NO, from_date=today, to_date=today, symbol=SYMBOL, page_size=10)
        print(f"Sổ lệnh: status={book.status}, {len(book.result or [])} phần tử")
    except TradingWSError as e:
        # status: 401 token hết hạn | 403 thiếu scope | 429 hết quota | 5xx lỗi server
        print(f"Server từ chối: status={e.status} error_code={e.error_code} server_message={e.server_message}")
        print("Lệnh là THẬT: kiểm tra sổ lệnh và hủy thủ công nếu lệnh còn mở.")
    finally:
        ws.close()  # luôn đóng socket
