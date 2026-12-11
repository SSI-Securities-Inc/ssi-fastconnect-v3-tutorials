"""
Sample 23 — Topic filter dạng danh sách mã (build_topic / build_topics)
=======================================================================
Từ SDK 3.4.2, bộ lọc "a-b-c" là DANH SÁCH mã nối bằng "-" (không phải khoảng theo chữ cái).
build_topic dựng 1 topic, build_topics dựng mỗi mã 1 topic. Hàm thuần: không cần mạng, không cần config.
Quy tắc: tối đa 100 mã khác nhau mỗi topic, mỗi mã 1-64 ký tự chữ/số/_, mã được viết hoa, dấu phẩy bị từ chối.

Luồng:
  1. build_topic với danh sách mã nối bằng "-" (mã chữ thường được viết hoa)
  2. build_topics: mỗi mã một topic
  3. Rổ chỉ số với interval "*"
  4. Dữ liệu sai bị chặn trước khi gửi (ValidationError)
"""

from ssi_sdk import ValidationError
from ssi_sdk.utils.topic import build_topic, build_topics

# --- Bước 1: Một topic cho danh sách mã ---
print(build_topic("trade", "SSI-VND-HPG", "tick"))   # trade.SSI-VND-HPG@tick
print(build_topic("trade", "ssi-vnd-hpg", "tick"))   # trade.SSI-VND-HPG@tick (viết hoa)

# --- Bước 2: Mỗi mã một topic ---
for topic in build_topics("quote", ["SSI", "VND", "HPG"]):
    print(topic)                                     # quote.SSI, quote.VND, quote.HPG

# --- Bước 3: Rổ chỉ số ---
print(build_topic("trade", "VN30", "*"))             # trade.VN30@*

# --- Bước 4: Dữ liệu sai bị chặn trước khi gửi ---
try:
    build_topic("trade", "SSI,VND", "tick")          # dấu phẩy không hợp lệ
except ValidationError as e:
    print(f"{type(e).__name__}: {e}")
