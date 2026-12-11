/**
 * Sample 14 — Dat roi huy nhieu lenh trong 1 request (batch)
 * ===========================================================
 * CANH BAO: GUI LENH THAT. Moi lenh la MUA Limit (LO) tai GIA SAN (xa thi truong), roi huy ngay.
 *
 * Luong:
 *   1. Doc gia san SSI tu master data (khong hardcode gia)
 *   2. Dung 3 lenh LO mua, moi lenh co clientRequestId rieng (<= 20 ky tu)
 *   3. placeBatchOrders -> doc ket qua TUNG lenh
 *   4. cancelBatchOrders cac lenh vua dat thanh cong (theo orderId)
 *
 * Luu y: toi da Config.maxBatchOrders lenh / batch (mac dinh 20), SDK tu choi lo lon hon; 1 lenh
 * sai co the lam ca batch bi tu choi; SDK khong tu retry. clientRequestId da dung trong ngay ->
 * DuplicateRequestError (HTTP 409), lenh goc co the dang nam tren san, kiem tra getTodayOrders
 * truoc khi lam gi them. Neu dung giua chung sau khi da dat, vao so lenh huy tay.
 */

import { Auth, Data, Trading, OrderSide, OrderType } from '@ssi.developer/ssi-sdk';
import { config, ACCOUNT_NO, OTP, maskAccount, assertConfigured } from './config.js';
import { ensureAuth } from './auth_helper.js';

assertConfigured({ trading: true });

const auth = new Auth(config);
await ensureAuth(auth, OTP);
const data = new Data(auth);
const trading = new Trading(auth);
// --- Buoc 1: Gia san SSI ---
const masterData = await data.marketData.getMasterData();
const ssi = masterData.find((m) => m.symbol === 'SSI');
if (!ssi || !(ssi.floor > 0)) {
  console.log('Khong co gia san SSI, dung lai, khong gui lenh.');
  process.exit(0);
}
const floorPrice = String(ssi.floor); // gia truyen dang chuoi
console.log(`Gia san SSI: ${floorPrice}`);
// --- Buoc 2: Dung 3 lenh LO mua ---
const tag = Date.now().toString(36); // clientRequestId <= 20 ky tu: 'b' + tag + '-' + stt
const items = [1, 2, 3].map((n) => ({
  accountNo: ACCOUNT_NO,
  symbol: 'SSI',
  side: OrderSide.BUY,
  quantity: 100,
  price: floorPrice,
  orderType: OrderType.LO,
  clientRequestId: `b${tag}-${n}`,
}));
// --- Buoc 3: Dat batch ---
console.log(`\n--- placeBatchOrders (${maskAccount(ACCOUNT_NO)}) ---`);
const placed = await trading.trading.placeBatchOrders(items);
console.log(`Batch ID: ${placed.batchRequestId}`);
for (const r of placed.results) {
  console.log(r.success
    ? `  OK   ${r.clientRequestId} orderId=${r.orderId} status=${r.status}`
    : `  FAIL ${r.clientRequestId} code=${r.errorCode} msg=${r.errorMessage}`);
}
// --- Buoc 4: Huy batch cac lenh dat thanh cong ---
const accepted = placed.results.filter((r) => r.success && r.orderId);
if (accepted.length > 0) {
  console.log('\n--- cancelBatchOrders ---');
  const cancelled = await trading.trading.cancelBatchOrders(
    accepted.map((r) => ({ accountNo: ACCOUNT_NO, orderId: r.orderId })),
  );
  for (const r of cancelled.results) {
    console.log(`  ${r.success ? 'OK  ' : 'FAIL'} orderId=${r.orderId} status=${r.status}${r.success ? '' : ` code=${r.errorCode}`}`);
  }
}
// --- Response Summary ---
console.log('\n[Response] placed_ok|placed_fail|cancel_requested');
console.log(`${accepted.length}|${placed.results.length - accepted.length}|${accepted.length}`);
