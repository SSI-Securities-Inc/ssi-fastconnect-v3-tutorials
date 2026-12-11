"""
Sample 19 (Async) — Sự kiện doanh nghiệp (Corporate actions)
=============================================================
Xem cổ tức, cổ phiếu thưởng, quyền mua... của các mã. Chỉ ĐỌC dữ liệu, không đặt lệnh.

Luồng:
  1. get_corporate_actions(): sự kiện của HÔM NAY (theo ngày của máy bạn)
  2. get_corporate_actions_historical(from, to): sự kiện trong một khoảng ngày ở quá khứ
  3. Lọc theo mã (symbol) và ngôn ngữ ("vn" / "en")
Ba lời gọi độc lập nên chạy song song bằng asyncio.gather.

Lưu ý:
  - SDK tự lấy hết các trang, bạn không cần tự phân trang.
  - Mọi trường là chuỗi đúng như server gửi: ngày dạng YYYY/MM/DD, ratio không được parse,
    trường server để trống là "".
  - Mỗi lần gọi historical tối đa 5 ngày; quá thì SDK báo ValidationError ngay tại client:
    hãy chia nhỏ khoảng ngày.
"""

import asyncio
from datetime import datetime, timedelta

from ssi_sdk import AsyncAuth, AsyncData
from auth_helper import ensure_auth_async
from config import config

DATE_FMT = "%Y/%m/%d"


async def main():
    async with AsyncAuth(config) as auth:
        await ensure_auth_async(auth)

        async with AsyncData(auth) as data:
            today = datetime.now()
            from_date = (today - timedelta(days=4)).strftime(DATE_FMT)
            to_date = today.strftime(DATE_FMT)

            # --- Bước 1-3: Gọi song song ---
            today_actions, range_actions, ssi_actions = await asyncio.gather(
                data.market_data.get_corporate_actions(),
                data.market_data.get_corporate_actions_historical(from_date, to_date),
                data.market_data.get_corporate_actions_historical(
                    from_date, to_date, symbol="SSI", language="en"
                ),
            )

            for title, actions in (
                ("Sự kiện doanh nghiệp hôm nay", today_actions),
                (f"Sự kiện từ {from_date} đến {to_date}", range_actions),
                ("Sự kiện của mã SSI (tiếng Anh)", ssi_actions),
            ):
                print(f"\n--- {title} ---")
                print(f"Tổng số sự kiện: {len(actions)}")
                for a in actions[:5]:
                    print(f"  {a.symbol} | GDKHQ: {a.exright_date or '-'} | Chốt: {a.record_date or '-'} | Tỷ lệ: {a.ratio or '-'} | {a.event_title}")


asyncio.run(main())
