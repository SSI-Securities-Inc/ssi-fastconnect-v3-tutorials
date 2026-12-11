/**
 * Sample 17 — Trading WebSocket: dat roi huy 1 lenh LO, xem vi the va so lenh
 * =============================================================================
 * Mac dinh CHI DOC (ket noi, query vi the + so lenh). De gui lenh THAT:
 *
 *   TRADING_WS_PLACE=1   dat 1 lenh MUA 100 SSI LO tai GIA SAN, 2 giay sau huy (LENH THAT)
 *
 * Token can scope tradingws:order:post / :delete, tradingws:position:get, tradingws:orderBook:get
 * (thieu scope: server tra 403). Trading / Stream khong tu ket noi, goi tradingWs(auth) tuong minh.
 *
 * Luong:
 *   1. (TRADING_WS_PLACE=1) lay gia san SSI tu master data
 *   2. Ket noi tradingWs(auth)
 *   3. placeOrder -> ack PD, cho 2 giay, cancelOrder
 *   4. queryPosition, queryOrderBook (chi in status va so phan tu)
 * Ack PD la dang cho xu ly; ket qua that xem so lenh hoac su kien lenh (sample 11).
 * Khong tu gui lai khi loi / timeout: kiem tra so lenh truoc.
 */

import { Auth, Data, OrderSide, OrderType, tradingWs, TradingWSError } from '@ssi.developer/ssi-sdk';
import { config, ACCOUNT_NO, OTP, maskAccount, assertConfigured } from './config.js';
import { ensureAuth } from './auth_helper.js';

assertConfigured({ trading: true });

const SYMBOL = 'SSI';
const ymd = (d) => `${d.getFullYear()}/${String(d.getMonth() + 1).padStart(2, '0')}/${String(d.getDate()).padStart(2, '0')}`;
const size = (result) => Object.keys(result ?? {}).length; // so phan tu / so khoa, khong in noi dung
let place = process.env.TRADING_WS_PLACE === '1';

const auth = new Auth(config);
await ensureAuth(auth, OTP);

// --- Buoc 1: Gia san (dat lenh nam cho, xa thi truong) ---
let floorPrice;
if (place) {
  const info = (await new Data(auth).marketData.getMasterData()).find((m) => m.symbol === SYMBOL);
  if (info && info.floor > 0) {
    floorPrice = String(info.floor);
    console.log(`Gia san ${SYMBOL}: ${floorPrice}`);
  } else {
    console.log(`Khong co gia san cua ${SYMBOL}, bo qua buoc dat lenh.`);
    place = false;
  }
}

// --- Buoc 2: Ket noi ---
const ws = await tradingWs(auth);
console.log(`Da ket noi trading WebSocket, tai khoan ${maskAccount(ACCOUNT_NO)}`);

try {
  if (place) {
    // --- Buoc 3: Dat lenh LO mua tai gia san, cho 2 giay roi huy ---
    const clientRequestId = `w${Date.now().toString(36)}`; // <= 20 ky tu
    const ack = await ws.placeOrder(ACCOUNT_NO, SYMBOL, OrderSide.BUY, 100, floorPrice, OrderType.LO, clientRequestId);
    console.log(`Ack dat lenh: orderId ${ack.orderId || '-'} | status ${ack.status}`);

    await new Promise((resolve) => setTimeout(resolve, 2000));
    if (ack.orderId) {
      const cancelled = await ws.cancelOrder(ACCOUNT_NO, ack.orderId);
      console.log(`Ack huy lenh: status ${cancelled.status}`);
    }
  } else {
    console.log('Bo qua dat/huy lenh (dat TRADING_WS_PLACE=1 de gui 1 lenh LO tai gia san roi huy).');
  }

  // --- Buoc 4: Vi the va so lenh ---
  const pos = await ws.queryPosition(ACCOUNT_NO, true);
  console.log(`Vi the: status ${pos.status}, ${size(pos.result)} phan tu`);

  const today = ymd(new Date()); // fromDate / toDate bat buoc, dang YYYY/MM/DD
  const book = await ws.queryOrderBook(ACCOUNT_NO, { fromDate: today, toDate: today, symbol: SYMBOL, pageIndex: 1, pageSize: 10 });
  console.log(`So lenh: status ${book.status}, ${size(book.result)} phan tu`);
} catch (err) {
  if (err instanceof TradingWSError) {
    // status: 401 token het han | 403 thieu scope | 429 het quota | 5xx loi server
    console.log(`Server tu choi: status ${err.status} | errorCode ${err.errorCode} | serverMessage ${err.serverMessage}`);
  } else {
    console.log(`Loi: ${err.message}`);
  }
  if (place) console.log('Lenh la THAT: kiem tra so lenh va huy thu cong neu lenh con mo.');
  process.exitCode = 1;
} finally {
  await ws.close(); // luon dong socket
}
