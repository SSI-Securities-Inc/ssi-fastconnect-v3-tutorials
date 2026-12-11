/**
 * Sample 18 — Bat loi SDK va doc retryAfterMs khi goi API doc
 * =============================================================
 * Bat dung loai loi cua SDK, doc retryAfterMs khi bi rate limit. Chi goi API doc (market data).
 *
 * Luong:
 *   1. Goi mot API doc hop le (master data)
 *   2. Goi API doc voi tham so sai de thay loi bi SDK chan tai client
 *   3. Bat loi theo thu tu: lop con truoc, lop cha sau
 *   4. Chi in message / code / status, khong in headers, body, config, token
 *
 * Luu y:
 *   - SDK tu cho Retry-After va thu lai GET toi da 3 lan (<= 30 giay moi lan). RateLimitError toi
 *     duoc code ban nghia la SDK da bo cuoc: doc retryAfterMs, cho roi chay lai.
 *   - Lenh dat/huy khong bao gio duoc SDK tu retry. DuplicateRequestError (409, con cua APIError):
 *     lenh goc co the dang nam tren san, tra so lenh, dung gui lai.
 *   - ForbiddenError (403, con cua AuthenticationError, can SDK >= 3.4.2): token con han nhung
 *     thieu scope, khong can OTP moi. Dat nhanh nay TRUOC AuthenticationError.
 */

import {
  Auth, Data, SSIError, APIError, AuthenticationError, ForbiddenError, RateLimitError, ValidationError,
} from '@ssi.developer/ssi-sdk';
import { config } from './config.js';
import { ensureAuth } from './auth_helper.js';

const auth = new Auth(config);
await ensureAuth(auth);

const data = new Data(auth);

let masterCount = 0;
let errorType = 'none';
try {
  // --- Buoc 1: Goi API doc hop le ---
  const master = await data.marketData.getMasterData();
  masterCount = master.length;
  console.log(`Master data: ${masterCount} ma`);

  // --- Buoc 2: language ngoai 'vn'/'en' -> SDK tu choi tai client, chua gui request ---
  await data.marketData.getCorporateActions(undefined, 'xx');
} catch (err) {
  // --- Buoc 3: Bat loi, lop con truoc lop cha ---
  if (!(err instanceof SSIError)) throw err;
  errorType = err.constructor.name;
  if (err instanceof RateLimitError) console.log(`Rate limit (HTTP 429): doi ${err.retryAfterMs ?? 'khong ro'} ms roi chay lai`);
  else if (err instanceof ValidationError) console.log(`ValidationError (chua gui request): ${err.message}`);
  else if (err instanceof ForbiddenError) console.log(`403 thieu quyen/scope (code=${err.code}): ${err.message}; khong can OTP moi`); // con cua AuthenticationError nen phai dung truoc no
  else if (err instanceof AuthenticationError) console.log(`Loi xac thuc (code=${err.code}): ${err.message}`);
  else if (err instanceof APIError) console.log(`Server tu choi: code=${err.code} status=${err.statusCode}: ${err.message}`);
  else console.log(`${errorType}: ${err.message}`);
}

// --- Response Summary ---
console.log('\n[Response] master_count|error_type');
console.log(`${masterCount}|${errorType}`);
