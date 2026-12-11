"""
Sample 15 (Async) — Vị thế (T1/T2 mua & bán) và sức mua PPMMR
===============================================================
Chỉ ĐỌC dữ liệu, không đặt lệnh.

Luồng:
  1. Vị thế cổ phiếu: số lượng, bán được, KL chờ về T1/T2 (cả mua lẫn bán)
  2. PPMMR cổ phiếu: sức mua, tỷ lệ margin, tiền mua/bán T0/T1/T2
  3. Phái sinh (nếu có derivative_account trong config.json): vị thế + PPMMR

Lưu ý:
  - t1/t2_buy_quantity, t1/t2_sell_quantity là KHỐI LƯỢNG cổ phiếu chờ về;
    buy_t0/t1/t2, sell_t0/t1/t2 của PPMMR là SỐ TIỀN (VND).
  - purchasing_power thay cho purchase_power (deprecated).
"""

import asyncio

from ssi_sdk import AsyncAuth, AsyncTrading
from auth_helper import ensure_auth_async
from helpers import mask_account
from config import config, ACCOUNT_NO, DERIVATIVE_ACCOUNT_NO, OTP


async def main():
    async with AsyncAuth(config) as auth:
        await ensure_auth_async(auth, otp=OTP)

        async with AsyncTrading(auth) as trading:
            # --- Bước 1: Vị thế cổ phiếu ---
            print(f"--- Vị thế cổ phiếu ({mask_account(ACCOUNT_NO)}) ---")
            for p in await trading.portfolio.get_equity_positions(ACCOUNT_NO):
                print(
                    f"  {p.symbol:<8} SL={p.quantity} bán được={p.sellable_quantity} giá vốn={p.cost_price:,.0f}"
                    f" | mua T1/T2={p.t1_buy_quantity}/{p.t2_buy_quantity} | bán T1/T2={p.t1_sell_quantity}/{p.t2_sell_quantity}"
                )

            # --- Bước 2: PPMMR cổ phiếu ---
            print("\n--- PPMMR cổ phiếu ---")
            eq = await trading.portfolio.get_equity_ppmmr(ACCOUNT_NO)
            print(f"  Sức mua (purchasing_power): {eq.purchasing_power:,.0f} | Tỷ lệ margin: {eq.margin_ratio}")
            print(f"  Tiền mua T0/T1/T2: {eq.buy_t0:,.0f} / {eq.buy_t1:,.0f} / {eq.buy_t2:,.0f}")
            print(f"  Tiền bán T0/T1/T2: {eq.sell_t0:,.0f} / {eq.sell_t1:,.0f} / {eq.sell_t2:,.0f}")

            # --- Bước 3: Phái sinh (tùy chọn) ---
            if DERIVATIVE_ACCOUNT_NO:
                print(f"\n--- Phái sinh ({mask_account(DERIVATIVE_ACCOUNT_NO)}) ---")
                all_pos = await trading.portfolio.get_derivative_positions(DERIVATIVE_ACCOUNT_NO)  # 1 AllDerivativePosition (không phải list, dù type hint ghi list)
                print(f"  Vị thế mở: {len(all_pos.open_positions)} | đóng: {len(all_pos.closed_positions)}")
                for p in all_pos.open_positions:
                    print(f"  {p.symbol:<12} long={p.long} short={p.short} net={p.net} floating P/L={p.floating_pl:,.0f}")
                dv = await trading.portfolio.get_derivative_ppmmr(DERIVATIVE_ACCOUNT_NO)
                print(f"  Số dư: {dv.account_balance:,.0f} | Tổng P/L: {dv.total_pl:,.0f} | Rút được: {dv.withdrawable:,.0f}")
            else:
                print("\n(Bỏ qua phái sinh: chưa có derivative_account trong config.json)")


if __name__ == "__main__":
    asyncio.run(main())
