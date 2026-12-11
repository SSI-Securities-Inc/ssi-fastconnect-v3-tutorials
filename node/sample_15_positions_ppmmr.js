/**
 * Sample 15 — Vi the (T1/T2 mua & ban) va suc mua PPMMR
 * =======================================================
 * Chi DOC du lieu, khong gui lenh.
 *
 * Luong:
 *   1. getEquityPositions: so luong, ban duoc, KL cho ve T1/T2 (ca mua lan ban)
 *   2. getEquityPpmmr: suc mua, ty le margin, tien mua/ban T0/T1/T2
 *   3. getDerivativePositions / getDerivativePpmmr (neu cau hinh derivative_account)
 *
 * Luu y:
 *   - t1/t2BuyQuantity, t1/t2SellQuantity la KHOI LUONG co phieu cho ve; buyT0/T1/T2,
 *     sellT0/T1/T2 cua PPMMR la SO TIEN (VND).
 *   - purchasingPower thay cho purchasePower (deprecated).
 */

import { Auth, Trading } from '@ssi.developer/ssi-sdk';
import { config, ACCOUNT_NO, DERIVATIVE_ACCOUNT_NO, OTP, maskAccount, assertConfigured } from './config.js';
import { ensureAuth } from './auth_helper.js';

assertConfigured({ trading: true });

const vnd = (x) => Number(x).toLocaleString('en-US', { maximumFractionDigits: 0 });
const auth = new Auth(config);
await ensureAuth(auth, OTP);
const trading = new Trading(auth);
// --- Buoc 1: Vi the co phieu ---
console.log(`--- 1. Vi the co phieu (${maskAccount(ACCOUNT_NO)}) ---`);
const positions = (await trading.portfolio.getEquityPositions(ACCOUNT_NO)) ?? [];
for (const p of positions) {
  console.log(
    `  ${p.symbol.padEnd(6)} SL=${p.quantity} ban duoc=${p.sellableQuantity} gia von=${vnd(p.costPrice)}` +
    ` | mua T1/T2=${p.t1BuyQuantity}/${p.t2BuyQuantity} | ban T1/T2=${p.t1SellQuantity}/${p.t2SellQuantity}`,
  );
}
// --- Buoc 2: PPMMR co phieu ---
console.log('\n--- 2. PPMMR co phieu ---');
const ppmmr = await trading.portfolio.getEquityPpmmr(ACCOUNT_NO);
if (ppmmr) { // undefined neu tai khoan khong co phan Equity
  console.log(`  Suc mua (purchasingPower): ${vnd(ppmmr.purchasingPower)} | Ty le margin: ${ppmmr.marginRatio}`);
  console.log(`  Tien mua T0/T1/T2: ${vnd(ppmmr.buyT0)} / ${vnd(ppmmr.buyT1)} / ${vnd(ppmmr.buyT2)}`);
  console.log(`  Tien ban T0/T1/T2: ${vnd(ppmmr.sellT0)} / ${vnd(ppmmr.sellT1)} / ${vnd(ppmmr.sellT2)}`);
}
// --- Buoc 3: Phai sinh (tuy chon) ---
if (!DERIVATIVE_ACCOUNT_NO.startsWith('<')) {
  console.log(`\n--- 3. Phai sinh (${maskAccount(DERIVATIVE_ACCOUNT_NO)}) ---`);
  const dpos = await trading.portfolio.getDerivativePositions(DERIVATIVE_ACCOUNT_NO);
  console.log(`  Vi the mo: ${dpos?.openPositions.length ?? 0} | dong: ${dpos?.closedPositions.length ?? 0}`);
  for (const p of dpos?.openPositions ?? []) {
    console.log(`  ${p.symbol} long=${p.long} short=${p.short} net=${p.net} floating P/L=${vnd(p.floatingPl)}`);
  }
  const dppmmr = await trading.portfolio.getDerivativePpmmr(DERIVATIVE_ACCOUNT_NO);
  if (dppmmr) console.log(`  So du: ${vnd(dppmmr.accountBalance)} | Tong P/L: ${vnd(dppmmr.totalPl)} | Rut duoc: ${vnd(dppmmr.withdrawable)}`);
} else {
  console.log('\n--- 3. Phai sinh: bo qua (chua cau hinh derivative_account) ---');
}
// --- Response Summary ---
console.log('\n[Response] equity_positions|purchasing_power|margin_ratio');
console.log(`${positions.length}|${ppmmr?.purchasingPower ?? 'N/A'}|${ppmmr?.marginRatio ?? 'N/A'}`);
