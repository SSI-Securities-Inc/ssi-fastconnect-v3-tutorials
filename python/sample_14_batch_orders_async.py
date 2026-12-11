"""
Sample 14 (Async) — Đặt rồi hủy nhiều lệnh trong 1 request (Batch Orders)
===========================================================================
CẢNH BÁO: gửi lệnh THẬT. Mọi lệnh là LO MUA tại giá sàn (xa thị trường), phải gõ YES mới gửi.

Luồng:
  1. Lấy giá sàn SSI từ master data
  2. Dựng 3 lệnh LO mua, mỗi lệnh có client_request_id riêng (<= 20 ký tự)
  3. place_batch_orders → đọc kết quả TỪNG lệnh
  4. cancel_batch_orders các lệnh vừa đặt thành công

Lưu ý:
  - Tối đa Config.max_batch_orders lệnh / batch (mặc định 20), SDK tự từ chối lô lớn hơn.
  - 1 lệnh sai có thể làm cả batch bị từ chối. SDK không tự retry.
  - client_request_id đã dùng trong ngày → DuplicateRequestError (HTTP 409); lệnh gốc có thể
    đang nằm trên sàn, kiểm tra sổ lệnh trước khi làm gì thêm.
  - Nếu dừng giữa chừng sau khi đã đặt, vào sổ lệnh hủy tay.
"""

import asyncio
import uuid
from decimal import Decimal

from ssi_sdk import AsyncAuth, AsyncData, AsyncTrading
from ssi_sdk.enums import OrderSide, OrderType
from auth_helper import ensure_auth_async
from helpers import confirm_real_orders, enum_value, mask_account, require_account
from config import config, ACCOUNT_NO, OTP


async def main():
    require_account(ACCOUNT_NO)
    confirm_real_orders("3 lệnh LO mua SSI (batch)")

    async with AsyncAuth(config) as auth:
        await ensure_auth_async(auth, otp=OTP)

        # --- Bước 1: Lấy giá sàn SSI làm giá đặt ---
        async with AsyncData(auth) as data:
            master_data = await data.market_data.get_master_data()
        master = next((m for m in master_data if m.symbol == "SSI"), None)
        if master is None or master.floor <= 0:
            raise SystemExit("Không có giá sàn SSI, dừng để an toàn.")
        floor_price = Decimal(str(master.floor))
        print(f"Giá sàn SSI: {floor_price}")

        async with AsyncTrading(auth) as trading:
            # --- Bước 2: Dựng 3 lệnh LO mua ---
            tag = uuid.uuid4().hex[:8]
            items = [
                {
                    "account_no": ACCOUNT_NO,
                    "symbol": "SSI",
                    "side": OrderSide.BUY,
                    "quantity": 100,
                    "price": floor_price,
                    "order_type": OrderType.LO,
                    "client_request_id": f"bt{tag}{i:02d}",  # <= 20 ký tự
                }
                for i in range(1, 4)
            ]

            # --- Bước 3: Đặt batch ---
            print(f"\n--- place_batch_orders ({mask_account(ACCOUNT_NO)}) ---")
            response = await trading.trading.place_batch_orders(items)
            print(f"Batch ID: {response.batch_request_id}")
            placed = []
            for r in response.results:
                if r.success:
                    placed.append(r.order_id)
                    print(f"  OK   {r.client_request_id} orderId={r.order_id} status={enum_value(r.status)}")
                else:
                    print(f"  FAIL {r.client_request_id} code={r.error_code} msg={r.error_message}")

            # --- Bước 4: Hủy batch các lệnh đặt thành công ---
            if placed:
                print("\n--- cancel_batch_orders ---")
                cancels = [{"account_no": ACCOUNT_NO, "order_id": oid} for oid in placed]  # đúng 1 trong order_id / client_request_id
                for r in (await trading.trading.cancel_batch_orders(cancels)).results:
                    print(f"  {'OK  ' if r.success else 'FAIL'} orderId={r.order_id} status={enum_value(r.status)} {r.error_code or ''}".rstrip())


if __name__ == "__main__":
    asyncio.run(main())
