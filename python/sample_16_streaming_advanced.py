"""
Sample 16 — Quản lý subscription trên một kết nối streaming
==============================================================
Theo dõi kết nối, subscribe cả sàn (board) và rổ chỉ số, xem server đang giữ topic nào, rồi hủy.

Luồng:
  1. Gắn on_connection / on_data TRƯỚC khi connect để không lỡ sự kiện "connected"
  2. connect, xem is_connected / reconnect_count / last_error
  3. subscribe_board (HNX) và subscribe_index (VN30)
  4. Lắng nghe 30 giây, chỉ đếm message
  5. list_subscription: server đang giữ topic nào
  6. unsubscribe_board rồi unsubscribe_all

Lưu ý: board có thể tạo hàng nghìn message/giây nên chỉ đếm, không in từng message.
Callback chạy trên thread riêng của SDK: giữ NGẮN.
"""

from collections import Counter

from ssi_sdk import Auth, Stream
from ssi_sdk.enums import Board
from auth_helper import ensure_auth
from config import config

counts: Counter = Counter()


def on_connection(event):
    # state: connected | reconnected | disconnected | failed
    err = f" | lỗi: {type(event.error).__name__}" if event.error else ""
    print(f"  [CONN] {event.state} (reconnect_count={event.reconnect_count}){err}")


def on_data(msg):
    counts[type(msg).__name__] += 1


with Auth(config) as auth:
    ensure_auth(auth)  # Không cần OTP cho market data

    with Stream(auth) as stream:
        ws = stream.streaming

        # --- Bước 1: Đăng ký callback trước khi connect ---
        ws.on_connection = on_connection
        ws.on_data = on_data

        # --- Bước 2: Kết nối và xem trạng thái ---
        ws.connect()
        print(f"is_connected={ws.is_connected} reconnect_count={ws.reconnect_count} last_error={ws.last_error}")

        # --- Bước 3: Subscribe cả sàn HNX và các mã thành phần VN30 ---
        ws.subscribe_board([Board.HNX])
        ws.subscribe_index(["VN30"])

        # --- Bước 4: Lắng nghe 30 giây ---
        print("\nĐang lắng nghe 30 giây...")
        try:
            ws.wait(timeout_ms=30_000)
        except KeyboardInterrupt:
            print("\nNgắt theo yêu cầu...")
        for name, n in counts.most_common():
            print(f"  {name:<22} {n}")

        # --- Bước 5: Server đang giữ những subscription nào ---
        subs = ws.list_subscription()  # {"trading": [...], "data": [...]}
        print(f"\nlist_subscription: data={len(subs['data'])} topic, trading={len(subs['trading'])} topic")
        for topic in subs["data"][:5]:
            print(f"  {topic}")

        # --- Bước 6: Hủy từng phần rồi hủy tất cả ---
        ws.unsubscribe_board([Board.HNX])  # board nặng nhất: hủy trước
        removed = ws.unsubscribe_all()
        print(f"unsubscribe_all đã gỡ: data={len(removed['data'])} topic")

        print(f"Kết thúc: is_connected={ws.is_connected}")
