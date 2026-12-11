"""
Sample 20 (Async) — Chữ ký Trading WebSocket (signature_encoding) và lỗi 401006 / 401008 / 401013
===================================================================================================
Hiểu signature_encoding của trading WebSocket và cách đọc lỗi chữ ký khi server từ chối (phiên bản async).
Sample này KHÔNG kết nối, KHÔNG ký, KHÔNG dùng private key, KHÔNG đặt lệnh, không cần config.json/Auth.
Lệnh thật qua trading WebSocket xem sample 17 (do người có thẩm quyền duyệt).

Luồng:
  1. Các giá trị signature_encoding: auto / hex / base64
  2. Dựng frame lỗi giả 401006 / 401008 / 401013, đưa qua unwrap() để SDK ném TradingWSError rồi đọc lỗi
  3. Phân biệt với lỗi không phải chữ ký (429) và xem gợi ý khi đang dùng base64
  4. Hướng xử lý an toàn (chỉ in ra, không có code gửi lại lệnh)

Lưu ý SDK 3.4.2:
  - "auto" nay ký hex ngay (trước 3.4.2 ký base64 rồi gửi lại hex); mọi chế độ đều KHÔNG gửi lại khi bị từ chối.
  - Chỉ lệnh ghi (order.*, fco.*) mới được ký; query.* không ký.
  - Với server_message thật, che dãy số dài trước khi in (sample dùng dữ liệu giả nên không cần).
"""

import asyncio

from ssi_sdk import TradingWSError
from ssi_sdk.enums import ServerErrorCode
from ssi_sdk.transport.trading_ws import unwrap


def read_error(status, code, message, encoding):
    """Dựng frame lỗi giả, để SDK ném TradingWSError rồi in status / error_code / tên mã / server_message."""
    frame = {"id": "demo-1", "status": status, "error": {"code": code, "message": message}}
    try:
        unwrap(frame, encoding)
    except TradingWSError as e:
        name = ServerErrorCode.from_value(e.error_code)
        print(f"  status={e.status} error_code={e.error_code} ({name.name if name else 'không có trong ServerErrorCode'})")
        print(f"    server_message: {e.server_message}")
        return e


async def main():
    # --- Bước 1: Các giá trị signature_encoding ---
    print("--- signature_encoding ---")
    print('  "auto"    mặc định, ký hex (khuyến nghị)')
    print('  "hex"     như "auto"')
    print('  "base64"  server kiểm hex nên thường bị từ chối')
    print('  Cách dùng khi mở trading WS: async_trading_ws(auth, signature_encoding="auto")')

    # --- Bước 2: Đọc lỗi chữ ký 401006 / 401008 / 401013 ---
    print("\n--- Lỗi chữ ký (frame giả, hint \"hex\") ---")
    for code in ("401006", "401008", "401013"):
        read_error(401, code, "Signature rejected (du lieu gia)", "hex")

    # --- Bước 3: Phân biệt với lỗi khác, và gợi ý khi đang dùng base64 ---
    print("\n--- Phân biệt ---")
    read_error(429, "429", "Too many requests (du lieu gia)", "hex")
    print("  -> không phải lỗi chữ ký, xử lý theo loại lỗi khác (xem sample 18)")
    print("\n  Cùng lỗi 401013 nhưng đang ký base64:")
    read_error(401, "401013", "Signature rejected (du lieu gia)", "base64")

    # --- Bước 4: Hướng xử lý an toàn khi bị từ chối chữ ký ---
    print("\n--- Hướng xử lý an toàn ---")
    print("  1. KHÔNG tự gửi lại lệnh: lệnh có thể đã được tạo bên server.")
    print("  2. Tra sổ lệnh trước: await query_order_book(from_date, to_date) (bắt buộc từ 3.4.2, dạng YYYY/MM/DD) theo symbol, đối chiếu client_request_id.")
    print("  3. Kiểm Config.private_key đúng là khóa đã đăng ký cho API key (không in khóa ra).")
    print("  4. Nếu đang dùng base64 thì chuyển sang auto/hex.")
    print("  Quyết định đặt lại lệnh thuộc người có thẩm quyền.")


asyncio.run(main())
