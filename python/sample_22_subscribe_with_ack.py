"""
Sample 22 — Subscribe có ack (Trading WebSocket)
================================================
subscribe thường chỉ gửi frame, không biết server nhận hay từ chối. Bản *_with_ack chờ server
báo lại (ack) và trả SubscribeAckResult. Sample chỉ subscribe sự kiện lệnh của 1 tài khoản, KHÔNG đặt lệnh.
Cần token có scope trading WebSocket (như sample 17); thiếu scope thì server từ chối.

Luồng:
  1. Kết nối trading_ws(auth)
  2. subscribe_order_events_with_ack(account) và chờ ack
  3. In kết quả ack: status, subscribed, partial, rejected, unparsed
  4. unsubscribe_all_events rồi đóng socket (finally)
"""

from ssi_sdk import Auth, TradingWSError, ValidationError, WebSocketError, trading_ws
from auth_helper import ensure_auth
from helpers import mask_account, require_account
from config import config, ACCOUNT_NO, OTP

require_account(ACCOUNT_NO)

with Auth(config) as auth:
    ensure_auth(auth, otp=OTP)

    ws = None
    try:
        # --- Bước 1: Kết nối trading WebSocket ---
        ws = trading_ws(auth)
        print(f"Đã kết nối trading WebSocket. Tài khoản: {mask_account(ACCOUNT_NO)}")

        # --- Bước 2: Subscribe sự kiện lệnh và chờ ack ---
        result = ws.subscribe_order_events_with_ack(ACCOUNT_NO)

        # --- Bước 3: In kết quả ack ---
        print(f"  status     : {result.status}")
        print(f"  subscribed : {result.subscribed}")
        print(f"  partial    : {result.partial}")
        for r in result.rejected:
            print(f"  rejected   : {r.category} x {r.count}")
        print(f"  unparsed   : {result.unparsed}")
        if result.partial or result.unparsed:
            print("  Cảnh báo: chỉ subscribe được một phần / kết quả chưa đầy đủ, kiểm tra lại.")

        # --- Bước 4: Bỏ subscribe ---
        ws.unsubscribe_all_events()
    except ValidationError:
        raise SystemExit("ValidationError: tham số không hợp lệ, chưa gửi gì.")
    except TradingWSError as e:
        # Không in thông điệp server/topic: topic chứa số tài khoản
        raise SystemExit(f"TradingWSError: status={e.status} code={e.error_code} (kiểm tra scope trading WS).")
    except WebSocketError as e:
        raise SystemExit(f"{type(e).__name__}: timeout chờ ack hoặc mất kết nối. "
                         "Chưa rõ server đã nhận chưa, kiểm tra lại trước khi subscribe lại.")
    finally:
        if ws is not None:
            ws.close()  # luôn đóng socket
