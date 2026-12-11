"""
Sample 18 (Async) — Bắt lỗi SDK và đọc retry_after_ms khi gọi API đọc
=======================================================================
Bắt đúng loại lỗi của SDK, đọc retry_after_ms khi bị rate limit. Chỉ gọi API đọc (market data).

Luồng:
  1. Gọi một API đọc hợp lệ (master data)
  2. Gọi API đọc với tham số sai để thấy lỗi bị SDK chặn tại client
  3. Bắt lỗi theo thứ tự: lớp con trước, lớp cha sau
  4. Chỉ in message / code / status, không in headers, body, config, token

Lưu ý:
  - SDK tự chờ Retry-After và thử lại GET tối đa 3 lần (<= 30 giây mỗi lần). RateLimitError tới
    được code bạn nghĩa là SDK đã bỏ cuộc: đọc retry_after_ms, chờ rồi chạy lại.
  - Lệnh đặt/hủy không bao giờ được SDK tự retry. DuplicateRequestError (409, con của APIError):
    lệnh gốc có thể đang nằm trên sàn, tra sổ lệnh, đừng gửi lại.
  - ForbiddenError (403, con của AuthenticationError, cần SDK >= 3.4.2): token còn hạn nhưng
    thiếu scope, không cần OTP mới. Đặt nhánh này TRƯỚC AuthenticationError.
"""

import asyncio

from ssi_sdk import AsyncAuth, AsyncData
from ssi_sdk.exceptions import (
    APIError, AuthenticationError, ForbiddenError, RateLimitError, SSIError, ValidationError,
)
from auth_helper import ensure_auth_async
from config import config


async def main():
    async with AsyncAuth(config) as auth:
        await ensure_auth_async(auth)

        async with AsyncData(auth) as data:
            try:
                # --- Bước 1: Gọi API đọc hợp lệ ---
                rows = await data.market_data.get_master_data()
                print(f"Master data: {len(rows)} mã")

                # --- Bước 2: language ngoài "vn"/"en" -> SDK từ chối tại client, chưa gửi request ---
                await data.market_data.get_corporate_actions(language="xx")
            # --- Bước 3: Bắt lỗi, lớp con trước lớp cha ---
            except RateLimitError as e:
                wait = e.retry_after_ms if e.retry_after_ms is not None else "không rõ"
                print(f"Rate limit (HTTP 429): đợi {wait} ms rồi chạy lại")
            except ValidationError as e:
                print(f"ValidationError (chưa gửi request): {e.message}")
            except ForbiddenError as e:  # con của AuthenticationError nên phải đứng trước nó
                print(f"403 thiếu quyền/scope (code={e.code}): {e.message}; không cần OTP mới")
            except AuthenticationError as e:
                print(f"Lỗi xác thực (code={e.code}): {e.message}")
            except APIError as e:
                print(f"Server từ chối: code={e.code} status={e.status_code}: {e.message}")
            except SSIError as e:
                print(f"{type(e).__name__}: {e.message}")


if __name__ == "__main__":
    asyncio.run(main())
