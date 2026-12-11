/*
Sample 20 — Chữ ký Trading WebSocket (signature encoding) và lỗi 401006 / 401008 / 401013
=========================================================================================
Hiểu signature encoding của trading WebSocket và cách đọc lỗi chữ ký khi server từ chối.
Sample này KHÔNG kết nối, KHÔNG ký, KHÔNG dùng private key, KHÔNG đặt lệnh, không cần config.json/Auth.
Lệnh thật qua trading WebSocket xem sample 17 (do người có thẩm quyền duyệt).

Luồng:
 1. Các giá trị signature encoding: auto / hex / base64
 2. Dựng frame lỗi giả 401006 / 401008 / 401013, đưa qua tradingws.Unwrap để SDK trả *TradingWSError rồi đọc lỗi
 3. Phân biệt với lỗi không phải chữ ký (429) và xem gợi ý khi đang dùng base64
 4. Hướng xử lý an toàn (chỉ in ra, không có code gửi lại lệnh)

Lưu ý SDK 3.4.2:
  - EncodingAuto nay ký hex ngay (trước 3.4.2 ký base64 rồi gửi lại hex); mọi chế độ đều KHÔNG gửi lại khi bị từ chối.
  - Chỉ lệnh ghi (order.*, fco.*) mới được ký; query.* không ký.
  - Với ServerMessage thật, che dãy số dài trước khi in (sample dùng dữ liệu giả nên không cần).
*/
package main

import (
	"errors"
	"fmt"
	"strconv"

	ssisdk "github.com/SSI-Securities-Inc/ssi-sdk-go/v3"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/tradingws"
)

// codeName trả tên ServerErrorCode của ba mã chữ ký (401013 còn có alias ErrSignatureInvalid).
func codeName(code string) string {
	n, _ := strconv.Atoi(code)
	switch c, _ := ssisdk.LookupServerErrorCode(n); c {
	case ssisdk.ErrSignatureMissing:
		return "ErrSignatureMissing"
	case ssisdk.ErrSignatureBodyEmpty:
		return "ErrSignatureBodyEmpty"
	case ssisdk.ErrSignatureMismatch:
		return "ErrSignatureMismatch"
	}
	return "không phải mã chữ ký"
}

// readError dựng frame lỗi giả để SDK trả *TradingWSError, rồi in Status / ErrorCode / tên mã / ServerMessage.
func readError(status float64, code, message, encoding string) {
	frame := map[string]interface{}{
		"id": "demo-1", "status": status, // JSON giải mã số thành float64
		"error": map[string]interface{}{"code": code, "message": message},
	}
	_, err := tradingws.Unwrap(frame, encoding)
	var wsErr *ssisdk.TradingWSError
	if errors.As(err, &wsErr) {
		fmt.Printf("  status=%d errorCode=%s (%s)\n", wsErr.Status, wsErr.ErrorCode, codeName(wsErr.ErrorCode))
		fmt.Printf("    serverMessage: %s\n", wsErr.ServerMessage)
	}
}

func main() {
	// --- Bước 1: Các giá trị signature encoding ---
	fmt.Println("--- signature encoding ---")
	fmt.Println(`  "auto"    mặc định, ký hex (khuyến nghị)`)
	fmt.Println(`  "hex"     như "auto"`)
	fmt.Println(`  "base64"  server kiểm hex nên thường bị từ chối`)
	fmt.Println("  Cách dùng khi mở trading WS: tradingws.WithSignatureEncoding(tradingws.EncodingAuto)")

	// --- Bước 2: Đọc lỗi chữ ký 401006 / 401008 / 401013 ---
	fmt.Println("\n--- Lỗi chữ ký (frame giả, hint \"auto\") ---")
	for _, code := range []string{"401006", "401008", "401013"} {
		readError(401, code, "Signature rejected (du lieu gia)", string(tradingws.EncodingAuto))
	}

	// --- Bước 3: Phân biệt với lỗi khác, và gợi ý khi đang dùng base64 ---
	fmt.Println("\n--- Phân biệt ---")
	readError(429, "429", "Too many requests (du lieu gia)", string(tradingws.EncodingAuto))
	fmt.Println("  -> không phải lỗi chữ ký, xử lý theo loại lỗi khác (xem sample 18)")
	fmt.Println("\n  Cùng lỗi 401013 nhưng đang ký base64:")
	readError(401, "401013", "Signature rejected (du lieu gia)", string(tradingws.EncodingBase64))

	// --- Bước 4: Hướng xử lý an toàn khi bị từ chối chữ ký ---
	fmt.Println("\n--- Hướng xử lý an toàn ---")
	fmt.Println("  1. KHÔNG tự gửi lại lệnh: lệnh có thể đã được tạo bên server.")
	fmt.Println("  2. Tra sổ lệnh trước: QueryOrderBook(FromDate, ToDate) (bắt buộc từ 3.4.2, dạng YYYY/MM/DD) theo symbol, đối chiếu ClientRequestID.")
	fmt.Println("  3. Kiểm Config.PrivateKey đúng là khóa đã đăng ký cho API key (không in khóa ra).")
	fmt.Println("  4. Nếu đang dùng base64 thì chuyển sang auto/hex.")
	fmt.Println("  Quyết định đặt lại lệnh thuộc người có thẩm quyền.")
}
