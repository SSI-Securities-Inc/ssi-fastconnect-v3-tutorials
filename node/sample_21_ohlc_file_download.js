/**
 * Sample 21 — Tai file OHLC (Parquet) ve dia
 * =============================================
 * Tai lich su OHLC dang file Parquet ve dia (khac getOhlc* tra du lieu trong bo nho).
 *
 * Luong:
 *   1. Xac thuc (du lieu thi truong khong can OTP, nhu sample 03)
 *   2. Goi ham tai: SDK tu xin link roi tai file ve thu muc dich
 *   3. Nhan OhlcFile[]: path, ky phu, sizeBytes, alreadyExisted
 *   4. Goi lai thi file co san duoc dung lai, khong tai lai
 *   5. Tai toan bo lich su nen ngay
 *
 * Luu y SDK 3.4.2:
 *   - Timeframe chi 1m / 15m (nen ngay dung downloadOhlcDailyHistory). Ngay dang YYYY/MM/DD, khong o tuong lai
 *     (gio UTC+7), sai thi nem ValidationError. Khong co du lieu thi tra mang rong.
 *   - File 1m phu ca tuan Thu Hai-CN, file 15m phu ca thang, file 1d la toan bo lich su. SDK khong doc Parquet,
 *     ban tu loc theo ngay. Tinh nang nay SDK ghi nhan la chua kiem voi server that.
 *   - Link tai do SDK tu xin va dung noi bo; sample khong in link hay token.
 */

import os from 'node:os';
import path from 'node:path';
import { Auth, Data, Timeframe } from '@ssi.developer/ssi-sdk';
import { config } from './config.js';
import { ensureAuth } from './auth_helper.js';

const SYMBOL = 'SSI';
const DEST_DIR = path.join(os.tmpdir(), 'ssi_ohlc'); // thu muc tam cua he dieu hanh, khong tu xoa

const show = (files) => {
  if (files.length === 0) console.log('  Khong co du lieu');
  for (const f of files) {
    console.log(`  ${path.basename(f.path)} | ky: ${f.periodStart}..${f.periodEnd} | ${f.sizeBytes} bytes | alreadyExisted=${f.alreadyExisted}`);
  }
};

const auth = new Auth(config);
await ensureAuth(auth);

const md = new Data(auth).marketData;
console.log(`Thu muc luu file: ${DEST_DIR}`);

// --- Buoc 1: Nen 1 phut, mot ngay (2025/12/01 la Thu Hai, file phu ca tuan) ---
console.log(`\n--- Nen 1 phut ${SYMBOL}, ngay 2025/12/01 ---`);
show(await md.downloadOhlcByDate(SYMBOL, Timeframe.MINUTE_1, '2025/12/01', DEST_DIR));

// --- Buoc 2: Nen 15 phut, mot ngay (file phu ca thang) ---
console.log(`\n--- Nen 15 phut ${SYMBOL}, ngay 2025/11/20 ---`);
show(await md.downloadOhlcByDate(SYMBOL, Timeframe.MINUTE_15, '2025/11/20', DEST_DIR));

// --- Buoc 3: Goi lai buoc 1: file co san nen alreadyExisted=true, khong tai lai ---
// Muon tai moi thi truyen { overwrite: true }.
console.log('\n--- Goi lai nen 1 phut (overwrite mac dinh false) ---');
show(await md.downloadOhlcByDate(SYMBOL, Timeframe.MINUTE_1, '2025/12/01', DEST_DIR));

// --- Buoc 4: Toan bo lich su nen ngay (ky la null, file ten <SYMBOL>.parquet) ---
console.log(`\n--- Lich su nen ngay ${SYMBOL} ---`);
show(await md.downloadOhlcDailyHistory(SYMBOL, DEST_DIR));

console.log('\nSDK khong doc Parquet: tu doc bang thu vien Parquet neu can (khong bat buoc).');
