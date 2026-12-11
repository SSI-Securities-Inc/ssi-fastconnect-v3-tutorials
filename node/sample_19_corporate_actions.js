/**
 * Sample 19 — Su kien doanh nghiep (Corporate actions)
 * =====================================================
 * Xem co tuc, co phieu thuong, quyen mua... cua cac ma. Chi DOC du lieu, khong dat lenh.
 *
 * Luong:
 *   1. getCorporateActions(): su kien cua HOM NAY (theo ngay cua may ban)
 *   2. getCorporateActionsHistorical(from, to): su kien trong mot khoang ngay o qua khu
 *   3. Loc theo ma (symbol) va ngon ngu ('vn' / 'en')
 *
 * Luu y:
 *   - SDK tu lay het cac trang, khong can tu phan trang.
 *   - Moi truong la chuoi dung nhu server gui: ngay dang YYYY/MM/DD, ratio khong duoc parse,
 *     truong server de trong la ''.
 *   - Moi lan goi historical toi da 5 ngay; qua thi SDK bao ValidationError ngay tai client:
 *     hay chia nho khoang ngay.
 */

import { Auth, Data } from '@ssi.developer/ssi-sdk';
import { config } from './config.js';
import { ensureAuth } from './auth_helper.js';

const auth = new Auth(config);
await ensureAuth(auth);

const data = new Data(auth);

// Ngay theo GIO MAY, dang YYYY/MM/DD (khong dung toISOString vi la UTC)
const fmtDate = (d) => d.toLocaleDateString('en-CA').replaceAll('-', '/');

// --- Buoc 1: Su kien cua hom nay ---
console.log('--- Su kien doanh nghiep hom nay ---');
const todayActions = await data.marketData.getCorporateActions();
console.log(`Tong so su kien: ${todayActions.length}`);
for (const a of todayActions.slice(0, 5)) {
  console.log(`  ${a.symbol} | GDKHQ: ${a.exrightDate || '-'} | Chot: ${a.recordDate || '-'} | Ty le: ${a.ratio || '-'} | ${a.eventTitle}`);
}

// --- Buoc 2: Su kien trong 5 ngay gan nhat ---
const now = new Date();
const fromDate = fmtDate(new Date(now.getFullYear(), now.getMonth(), now.getDate() - 4));
const toDate = fmtDate(now);
console.log(`\n--- Su kien tu ${fromDate} den ${toDate} ---`);
const rangeActions = await data.marketData.getCorporateActionsHistorical(fromDate, toDate);
console.log(`Tong so su kien: ${rangeActions.length}`);
for (const a of rangeActions.slice(0, 5)) {
  console.log(`  ${a.symbol} | GDKHQ: ${a.exrightDate || '-'} | Chot: ${a.recordDate || '-'} | Ty le: ${a.ratio || '-'} | ${a.eventTitle}`);
}

// --- Buoc 3: Loc theo ma, tra tieu de bang tieng Anh ---
console.log('\n--- Su kien cua ma SSI (tieng Anh) ---');
const ssiActions = await data.marketData.getCorporateActionsHistorical(fromDate, toDate, 'SSI', 'en');
console.log(`Tong so su kien: ${ssiActions.length}`);
for (const a of ssiActions.slice(0, 5)) {
  console.log(`  ${a.symbol} | GDKHQ: ${a.exrightDate || '-'} | Chot: ${a.recordDate || '-'} | Ty le: ${a.ratio || '-'} | ${a.eventTitle}`);
}

// --- Response Summary ---
console.log('\n[Response] today_count|range_count|ssi_range_count');
console.log(`${todayActions.length}|${rangeActions.length}|${ssiActions.length}`);
