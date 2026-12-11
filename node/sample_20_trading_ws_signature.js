/**
 * Sample 20 — Chu ky Trading WebSocket (signatureEncoding) va loi 401006 / 401008 / 401013
 * ===========================================================================================
 * Hieu signatureEncoding cua trading WebSocket va cach doc loi chu ky khi server tu choi.
 * Sample nay KHONG ket noi, KHONG ky, KHONG dung private key, KHONG dat lenh, khong can config.json/Auth.
 * Lenh that qua trading WebSocket xem sample 17 (do nguoi co tham quyen duyet).
 *
 * Luong:
 *   1. Cac gia tri signatureEncoding: auto / hex / base64
 *   2. Dung frame loi gia 401006 / 401008 / 401013, dua qua unwrap() de SDK nem TradingWSError roi doc loi
 *   3. Phan biet voi loi khong phai chu ky (429) va xem goi y khi dang dung base64
 *   4. Huong xu ly an toan (chi in ra, khong co code gui lai lenh)
 *
 * Luu y SDK 3.4.2:
 *   - 'auto' nay ky hex ngay (truoc 3.4.2 ky base64 roi gui lai hex); moi che do deu KHONG gui lai khi bi tu choi.
 *   - Chi lenh ghi (order.*, fco.*) moi duoc ky; query.* khong ky.
 *   - Voi serverMessage that, che day so dai truoc khi in (sample dung du lieu gia nen khong can).
 */

import { unwrap, TradingWSError, ServerErrorCode } from '@ssi.developer/ssi-sdk';

const SIGNATURE_NAMES = {
  [ServerErrorCode.SIGNATURE_MISSING]: 'SIGNATURE_MISSING',
  [ServerErrorCode.SIGNATURE_BODY_EMPTY]: 'SIGNATURE_BODY_EMPTY',
  [ServerErrorCode.SIGNATURE_MISMATCH]: 'SIGNATURE_MISMATCH',
};

// Dung frame loi gia, de SDK nem TradingWSError roi in status / errorCode / ten ma / serverMessage.
function readError(status, code, message, encoding) {
  const frame = { id: 'demo-1', status, error: { code, message } };
  try {
    unwrap(frame, encoding);
  } catch (err) {
    if (!(err instanceof TradingWSError)) throw err;
    const name = SIGNATURE_NAMES[Number(err.errorCode)] ?? 'khong phai ma chu ky';
    console.log(`  status=${err.status} errorCode=${err.errorCode} (${name})`);
    console.log(`    message: ${err.message}`);
  }
}

// --- Buoc 1: Cac gia tri signatureEncoding ---
console.log('--- signatureEncoding ---');
console.log("  'auto'    mac dinh, ky hex (khuyen nghi)");
console.log("  'hex'     nhu 'auto'");
console.log("  'base64'  server kiem hex nen thuong bi tu choi");
console.log("  Cach dung khi mo trading WS: tradingWs(auth, { signatureEncoding: 'auto' })");

// --- Buoc 2: Doc loi chu ky 401006 / 401008 / 401013 ---
console.log('\n--- Loi chu ky (frame gia, hint "hex") ---');
for (const code of ['401006', '401008', '401013']) {
  readError(401, code, 'Signature rejected (du lieu gia)', 'hex');
}

// --- Buoc 3: Phan biet voi loi khac, va goi y khi dang dung base64 ---
console.log('\n--- Phan biet ---');
readError(429, '429', 'Too many requests (du lieu gia)', 'hex');
console.log('  -> khong phai loi chu ky, xu ly theo loai loi khac (xem sample 18)');
console.log('\n  Cung loi 401013 nhung dang ky base64:');
readError(401, '401013', 'Signature rejected (du lieu gia)', 'base64');

// --- Buoc 4: Huong xu ly an toan khi bi tu choi chu ky ---
console.log('\n--- Huong xu ly an toan ---');
console.log('  1. KHONG tu gui lai lenh: lenh co the da duoc tao ben server.');
console.log('  2. Tra so lenh truoc: queryOrderBook(fromDate, toDate) (bat buoc tu 3.4.2, dang YYYY/MM/DD) theo symbol, doi chieu clientRequestId.');
console.log('  3. Kiem Config.privateKey dung la khoa da dang ky cho API key (khong in khoa ra).');
console.log('  4. Neu dang dung base64 thi chuyen sang auto/hex.');
console.log('  Quyet dinh dat lai lenh thuoc nguoi co tham quyen.');
