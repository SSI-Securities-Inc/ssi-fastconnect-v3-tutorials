/**
 * Sample 22 — Subscribe co ack (Trading WebSocket)
 * ================================================
 * subscribe thuong chi gui frame, khong biet server nhan hay tu choi. Ban *WithAck cho server bao lai
 * (ack) va tra SubscribeAckResult. Sample chi subscribe su kien lenh cua 1 tai khoan, KHONG dat lenh.
 * Can token co scope trading WebSocket (nhu sample 17); thieu scope thi server tu choi.
 *
 * Luong:
 *   1. Ket noi tradingWs(auth)
 *   2. subscribeOrderEventsWithAck(account) va cho ack
 *   3. In ket qua ack: status, subscribed, partial, rejected, unparsed
 *   4. unsubscribeAllEvents roi dong socket (finally)
 */

import { Auth, tradingWs, TradingWSError, ValidationError, WebSocketError } from '@ssi.developer/ssi-sdk';
import { config, ACCOUNT_NO, OTP, maskAccount, assertConfigured } from './config.js';
import { ensureAuth } from './auth_helper.js';

assertConfigured({ trading: true });

const auth = new Auth(config);
await ensureAuth(auth, OTP);

let ws;
try {
  // --- Buoc 1: Ket noi trading WebSocket ---
  ws = await tradingWs(auth);
  console.log(`Da ket noi trading WebSocket. Tai khoan: ${maskAccount(ACCOUNT_NO)}`);

  // --- Buoc 2: Subscribe su kien lenh va cho ack ---
  const result = await ws.subscribeOrderEventsWithAck(ACCOUNT_NO);

  // --- Buoc 3: In ket qua ack ---
  const unparsed = result.unparsed ?? false; // SDK chi gan unparsed khi co phan khong doc duoc
  console.log(`  status     : ${result.status}`);
  console.log(`  subscribed : ${result.subscribed}`);
  console.log(`  partial    : ${result.partial}`);
  for (const r of result.rejected) console.log(`  rejected   : ${r.category} x ${r.count}`);
  console.log(`  unparsed   : ${unparsed}`);
  if (result.partial || unparsed) console.log('  Canh bao: chi subscribe duoc mot phan / ket qua chua day du, kiem tra lai.');

  // --- Buoc 4: Bo subscribe ---
  await ws.unsubscribeAllEvents();

  // --- Response Summary ---
  console.log('\n[Response] status|subscribed|partial|unparsed');
  console.log(`${result.status}|${result.subscribed}|${result.partial}|${unparsed}`);
} catch (err) {
  // Khong in thong diep server/topic: topic chua so tai khoan
  if (err instanceof ValidationError) console.log('ValidationError: tham so khong hop le, chua gui gi.');
  else if (err instanceof TradingWSError) console.log(`TradingWSError: status=${err.status} code=${err.errorCode} (kiem tra scope trading WS).`);
  else if (err instanceof WebSocketError) console.log(`${err.name}: timeout cho ack hoac mat ket noi. Chua ro server da nhan chua, kiem tra lai truoc khi subscribe lai.`);
  else throw err;
  process.exitCode = 1;
} finally {
  await ws?.close(); // luon dong socket
}
