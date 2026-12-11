"""
Sample 21 (Async) — Tải file OHLC (Parquet) về đĩa
====================================================
Tải lịch sử OHLC dạng file Parquet về đĩa (khác get_ohlc_* trả dữ liệu trong bộ nhớ), phiên bản async.

Luồng:
  1. Xác thực (dữ liệu thị trường không cần OTP, như sample 03)
  2. Gọi hàm tải: SDK tự xin link rồi tải file về thư mục đích
  3. Nhận list[OHLCFile]: path, kỳ phủ, size_bytes, already_existed
  4. Gọi lại thì file có sẵn được dùng lại, không tải lại
  5. Tải toàn bộ lịch sử nến ngày

Lưu ý SDK 3.4.2:
  - Timeframe chỉ 1m / 15m (nến ngày dùng download_ohlc_daily_history). Ngày dạng YYYY/MM/DD, không ở tương lai
    (giờ UTC+7), sai thì ném ValidationError. Không có dữ liệu thì trả danh sách rỗng.
  - File 1m phủ cả tuần Thứ Hai-CN, file 15m phủ cả tháng, file 1d là toàn bộ lịch sử. SDK không đọc Parquet,
    bạn tự lọc theo ngày. Tính năng này SDK ghi nhận là chưa kiểm với server thật.
  - Link tải do SDK tự xin và dùng nội bộ; sample không in link hay token.
"""

import asyncio
import os
import tempfile

from ssi_sdk import AsyncAuth, AsyncData
from ssi_sdk.enums import Timeframe
from auth_helper import ensure_auth_async
from config import config

SYMBOL = "SSI"
DEST_DIR = os.path.join(tempfile.gettempdir(), "ssi_ohlc")  # thư mục tạm của hệ điều hành, không tự xóa


def show(files):
    if not files:
        print("  Không có dữ liệu")
    for f in files:
        print(f"  {os.path.basename(f.path)} | kỳ: {f.period_start}..{f.period_end} | {f.size_bytes} bytes | already_existed={f.already_existed}")


async def main():
    async with AsyncAuth(config) as auth:
        await ensure_auth_async(auth)

        async with AsyncData(auth) as data:
            md = data.market_data
            print(f"Thư mục lưu file: {DEST_DIR}")

            # --- Bước 1: Nến 1 phút, một ngày (2025/12/01 là Thứ Hai, file phủ cả tuần) ---
            print(f"\n--- Nến 1 phút {SYMBOL}, ngày 2025/12/01 ---")
            show(await md.download_ohlc_by_date(SYMBOL, Timeframe.MINUTE_1, "2025/12/01", DEST_DIR))

            # --- Bước 2: Nến 15 phút, một ngày (file phủ cả tháng) ---
            print(f"\n--- Nến 15 phút {SYMBOL}, ngày 2025/11/20 ---")
            show(await md.download_ohlc_by_date(SYMBOL, Timeframe.MINUTE_15, "2025/11/20", DEST_DIR))

            # --- Bước 3: Gọi lại bước 1: file có sẵn nên already_existed=True, không tải lại ---
            # Muốn tải mới thì truyền overwrite=True.
            print("\n--- Gọi lại nến 1 phút (overwrite=False) ---")
            show(await md.download_ohlc_by_date(SYMBOL, Timeframe.MINUTE_1, "2025/12/01", DEST_DIR))

            # --- Bước 4: Toàn bộ lịch sử nến ngày (kỳ là None, file tên <SYMBOL>.parquet) ---
            print(f"\n--- Lịch sử nến ngày {SYMBOL} ---")
            show(await md.download_ohlc_daily_history(SYMBOL, DEST_DIR))

    print("\nSDK không đọc Parquet: tự đọc bằng pandas/pyarrow nếu cần (không bắt buộc).")


asyncio.run(main())
