"""
Sample 19 — Sự kiện doanh nghiệp (Corporate actions)
=====================================================
Xem cổ tức, cổ phiếu thưởng, quyền mua... của các mã. Chỉ ĐỌC dữ liệu, không đặt lệnh.

Luồng:
  1. get_corporate_actions(): sự kiện của HÔM NAY (theo ngày của máy bạn)
  2. get_corporate_actions_historical(from, to): sự kiện trong một khoảng ngày ở quá khứ
  3. Lọc theo mã (symbol) và ngôn ngữ ("vn" / "en")

Lưu ý:
  - SDK tự lấy hết các trang, bạn không cần tự phân trang.
  - Mọi trường là chuỗi đúng như server gửi: ngày dạng YYYY/MM/DD, ratio không được parse,
    trường server để trống là "".
  - Mỗi lần gọi historical tối đa 5 ngày; quá thì SDK báo ValidationError ngay tại client:
    hãy chia nhỏ khoảng ngày.
"""

from datetime import datetime, timedelta

from ssi_sdk import Auth, Data
from auth_helper import ensure_auth
from config import config

DATE_FMT = "%Y/%m/%d"

with Auth(config) as auth:
    ensure_auth(auth)

    with Data(auth) as data:
        # --- Bước 1: Sự kiện của hôm nay ---
        print("--- Sự kiện doanh nghiệp hôm nay ---")
        today_actions = data.market_data.get_corporate_actions()
        print(f"Tổng số sự kiện: {len(today_actions)}")
        for a in today_actions[:5]:
            print(f"  {a.symbol} | GDKHQ: {a.exright_date or '-'} | Chốt: {a.record_date or '-'} | Tỷ lệ: {a.ratio or '-'} | {a.event_title}")

        # --- Bước 2: Sự kiện trong 5 ngày gần nhất ---
        today = datetime.now()
        from_date = (today - timedelta(days=4)).strftime(DATE_FMT)
        to_date = today.strftime(DATE_FMT)
        print(f"\n--- Sự kiện từ {from_date} đến {to_date} ---")
        range_actions = data.market_data.get_corporate_actions_historical(from_date, to_date)
        print(f"Tổng số sự kiện: {len(range_actions)}")
        for a in range_actions[:5]:
            print(f"  {a.symbol} | GDKHQ: {a.exright_date or '-'} | Chốt: {a.record_date or '-'} | Tỷ lệ: {a.ratio or '-'} | {a.event_title}")

        # --- Bước 3: Lọc theo mã, trả tiêu đề bằng tiếng Anh ---
        print("\n--- Sự kiện của mã SSI (tiếng Anh) ---")
        ssi_actions = data.market_data.get_corporate_actions_historical(
            from_date, to_date, symbol="SSI", language="en"
        )
        print(f"Tổng số sự kiện: {len(ssi_actions)}")
        for a in ssi_actions[:5]:
            print(f"  {a.symbol} | GDKHQ: {a.exright_date or '-'} | Chốt: {a.record_date or '-'} | Tỷ lệ: {a.ratio or '-'} | {a.event_title}")
