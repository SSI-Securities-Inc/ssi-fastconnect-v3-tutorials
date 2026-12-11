/**
 * Sample 16 — Quan ly subscription tren mot ket noi streaming
 * =============================================================
 * Theo doi ket noi, subscribe ca san (board) va ro chi so, xem server dang giu topic nao, roi huy.
 *
 * Luong:
 *   1. onConnection / onData dang ky TRUOC khi connect de khong lo su kien 'connected'
 *   2. connect, doc isConnected / reconnectCount / lastError
 *   3. subscribeBoard (HNX) va subscribeIndex (VN30)
 *   4. Lang nghe 30 giay, chi dem message
 *   5. listSubscription: server dang giu topic nao
 *   6. unsubscribeBoard roi unsubscribeAll, disconnect
 *
 * Luu y: board co the tao hang nghin message/giay nen chi dem, khong in tung message.
 * Moi ham subscribe/unsubscribe/disconnect tra ve Promise -> await.
 */

import { Auth, Stream, Board } from '@ssi.developer/ssi-sdk';
import { config } from './config.js';
import { ensureAuth } from './auth_helper.js';

const counts = new Map();

const auth = new Auth(config);
await ensureAuth(auth); // Khong can OTP cho market data
const stream = new Stream(auth);
const s = stream.streaming;

// --- Buoc 1: Dang ky callback truoc khi connect ---
s.onConnection = (event) => {
  // state: 'connected' | 'reconnected' | 'disconnected' | 'failed'
  console.log(
    `  [CONNECTION] ${event.state} | reconnectCount: ${event.reconnectCount}` +
    (event.error ? ` | loi: ${event.error.message}` : ''),
  );
};
s.onData = (msg) => {
  const kind = msg.type ?? 'data';
  counts.set(kind, (counts.get(kind) ?? 0) + 1);
};

// --- Buoc 2: Ket noi va xem trang thai ---
await s.connect();
console.log(`isConnected: ${s.isConnected} | reconnectCount: ${s.reconnectCount} | lastError: ${s.lastError ?? 'khong'}`);

// --- Buoc 3: Subscribe ca san HNX va co phieu thanh phan VN30 ---
await s.subscribeBoard([Board.HNX]);
await s.subscribeIndex(['VN30']);

// --- Buoc 4: Lang nghe 30 giay ---
console.log('\nDang lang nghe 30 giay...');
await s.wait(30_000);
console.log([...counts].map(([k, v]) => `  ${k}: ${v}`).join('\n') || '  (chua co du lieu)');

// --- Buoc 5: Server dang giu nhung topic nao ---
const subs = await s.listSubscription();
console.log(`\nlistSubscription: ${subs.data.length} topic data, ${subs.trading.length} topic trading`);
console.log(`  Data (toi da 5): ${subs.data.slice(0, 5).join(', ')}`);

// --- Buoc 6: Huy tung phan roi huy tat ca ---
await s.unsubscribeBoard([Board.HNX]); // board nang nhat: huy truoc
const removed = await s.unsubscribeAll();
console.log(`unsubscribeAll da go: ${removed.data.length} topic data`);

await stream.disconnect();
console.log(`isConnected: ${s.isConnected}. Hoan tat.`);
