/**
 * Sample 23 — Topic filter dang danh sach ma (buildTopic / buildTopics)
 * =====================================================================
 * Tu SDK 3.4.2, bo loc "a-b-c" la DANH SACH ma noi bang "-" (khong phai khoang theo chu cai).
 * buildTopic dung 1 topic, buildTopics dung moi ma 1 topic. Ham thuan: khong can mang, khong can config.
 * Quy tac: toi da 100 ma khac nhau moi topic, moi ma 1-64 ky tu chu/so/_, ma duoc viet hoa, dau phay bi tu choi.
 *
 * Luong:
 *   1. buildTopic voi danh sach ma noi bang "-" (ma chu thuong duoc viet hoa)
 *   2. buildTopics: moi ma mot topic
 *   3. Ro chi so voi interval "*"
 *   4. Du lieu sai bi chan truoc khi gui (ValidationError)
 */

import { buildTopic, buildTopics, ValidationError } from '@ssi.developer/ssi-sdk';

// --- Buoc 1: Mot topic cho danh sach ma ---
const list = buildTopic('trade', 'SSI-VND-HPG', 'tick');
console.log(list);                                  // trade.SSI-VND-HPG@tick
console.log(buildTopic('trade', 'ssi-vnd-hpg', 'tick')); // trade.SSI-VND-HPG@tick (viet hoa)

// --- Buoc 2: Moi ma mot topic ---
const topics = buildTopics('quote', ['SSI', 'VND', 'HPG']);
topics.forEach((t) => console.log(t));              // quote.SSI, quote.VND, quote.HPG

// --- Buoc 3: Ro chi so ---
console.log(buildTopic('trade', 'VN30', '*'));      // trade.VN30@*

// --- Buoc 4: Du lieu sai bi chan truoc khi gui ---
try {
  buildTopic('trade', 'SSI,VND', 'tick');           // dau phay khong hop le
} catch (err) {
  if (!(err instanceof ValidationError)) throw err;
  console.log(`${err.name}: ${err.message}`);
}

// --- Response Summary ---
console.log('\n[Response] topic|topics_count');
console.log(`${list}|${topics.length}`);
