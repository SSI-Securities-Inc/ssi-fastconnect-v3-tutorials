/*
Sample 17 — Trading WebSocket: đặt rồi hủy một lệnh LO, xem vị thế và sổ lệnh
===============================================================================
CẢNH BÁO: sample này GỬI LỆNH THẬT qua WebSocket (LO MUA 100 SSI tại GIÁ SÀN, xa thị trường,
hủy sau 2 giây). Chạy trên tài khoản bạn được phép giao dịch; sample hỏi gõ YES trước khi gửi.
Cần private_key trong config.json (lệnh ghi được ký RSA) và scope tradingws:order:post / :delete,
tradingws:position:get, tradingws:orderBook:get (thiếu scope: server trả 403).

Luồng:
 1. floorPrice: giá sàn của SSI từ master data
 2. tradingws.TradingWS: mở kết nối (cùng token với REST); luôn Close khi xong
 3. PlaceOrder: LO mua tại giá sàn, ClientRequestID tự đặt -> ack trạng thái PD
 4. Chờ 2 giây rồi CancelOrder theo OrderID
 5. QueryPosition, QueryOrderBook (chỉ in Status và hình dạng kết quả)

Ack PD là đang chờ xử lý; kết quả thật xem sổ lệnh hoặc sự kiện lệnh (sample 11).
Lệnh ghi bị timeout KHÔNG được gửi lại tự động: kiểm tra sổ lệnh trước.
*/
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	ssisdk "github.com/SSI-Securities-Inc/ssi-sdk-go/v3"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/auth"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/ssi"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/trading"
	"github.com/SSI-Securities-Inc/ssi-sdk-go/v3/tradingws"
)

const (
	wsSymbol = "SSI"
	wsQty    = 100
)

func main() {
	config, app := loadConfig()
	mustHave("private_key", app.PrivateKey) // lệnh ghi qua WebSocket được ký RSA
	mustHave("equity_account", app.EquityAccount)
	accountNo := app.EquityAccount

	a := ssi.NewAuth(config)
	defer a.Close()
	ensureAuth(a, app.OTP)

	// --- Bước 1: Giá sàn (đặt lệnh nằm chờ, xa thị trường) ---
	floor := floorPrice(ssi.NewData(a), wsSymbol)
	fmt.Printf("Tài khoản %s | %s giá sàn %.0f | KL %d\n", maskAccount(accountNo), wsSymbol, floor, wsQty)
	if !confirmRealOrders(fmt.Sprintf("sẽ gửi 1 lệnh MUA THẬT %s x %d @ %.0f (giá sàn) qua Trading WebSocket", wsSymbol, wsQty, floor)) {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// --- Bước 2: Kết nối. Lỗi từ chối lúc bắt tay (thiếu scope, chữ ký sai...) trả về ở đây. ---
	ws, err := tradingws.TradingWS(ctx, a)
	if err != nil {
		reportWSError("TradingWS", err)
		return
	}
	defer ws.Close()
	fmt.Println("Đã kết nối Trading WebSocket.")

	// --- Bước 3: Đặt lệnh LO mua tại giá sàn ---
	clientRequestID := "W" + time.Now().Format("0102150405") // <= 20 ký tự
	placed, err := ws.PlaceOrder(ctx, accountNo, wsSymbol, trading.OrderSideBuy, wsQty, floor, trading.OrderTypeLO, clientRequestID)
	if err != nil {
		reportWSError("PlaceOrder", err)
		fmt.Println("  Không gửi lại tự động. Kiểm tra sổ lệnh và hủy thủ công nếu lệnh còn mở.")
		return
	}
	fmt.Printf("Ack đặt lệnh: OrderID %s | Status %s\n", placed.OrderID, placed.Status)

	// --- Bước 4: Chờ 2 giây rồi hủy ---
	time.Sleep(2 * time.Second)
	cancelled := false
	if placed.OrderID != "" {
		res, err := ws.CancelOrder(ctx, accountNo, placed.OrderID, "")
		if err != nil {
			reportWSError("CancelOrder", err)
			fmt.Println("  Kiểm tra sổ lệnh và hủy thủ công nếu lệnh còn mở.")
		} else {
			cancelled = true
			fmt.Printf("Ack hủy lệnh: OrderID %s | Status %s\n", res.OrderID, res.Status)
		}
	}

	// --- Bước 5: Vị thế và sổ lệnh ---
	pos, err := ws.QueryPosition(ctx, accountNo, false)
	if err != nil {
		reportWSError("QueryPosition", err)
	} else {
		fmt.Printf("Vị thế: Status %d | %s\n", pos.Status, describeResult(pos.Result))
	}

	today := time.Now().Format("2006/01/02") // FromDate / ToDate bắt buộc, dạng YYYY/MM/DD
	orderRows := -1
	book, err := ws.QueryOrderBook(ctx, tradingws.OrderBookQuery{
		AccountNo: accountNo, FromDate: today, ToDate: today, Symbol: wsSymbol, PageIndex: 1, PageSize: 20,
	})
	if err != nil {
		reportWSError("QueryOrderBook", err)
	} else {
		fmt.Printf("Sổ lệnh: Status %d | %s\n", book.Status, describeResult(book.Result))
		if rows, ok := book.Result.([]interface{}); ok {
			orderRows = len(rows)
		}
	}

	// --- Response Summary ---
	fmt.Println("\n[Response] placed|cancelled|order_book_rows")
	fmt.Printf("%v|%v|%d\n", placed.OrderID != "", cancelled, orderRows)
}

// describeResult chỉ mô tả hình dạng kết quả, không in nội dung (có thể chứa số tài khoản).
func describeResult(v interface{}) string {
	switch r := v.(type) {
	case []interface{}:
		return fmt.Sprintf("danh sách %d phần tử", len(r))
	case map[string]interface{}:
		return fmt.Sprintf("đối tượng %d trường", len(r))
	case nil:
		return "không có dữ liệu"
	default:
		return fmt.Sprintf("kiểu %T", v)
	}
}

// reportWSError in Status / ErrorCode / ServerMessage của TradingWSError (xem sample 18), không in frame hay token.
func reportWSError(op string, err error) {
	var wsErr *ssisdk.TradingWSError
	switch {
	case errors.As(err, &wsErr):
		fmt.Printf("  %s: server từ chối status=%d error_code=%s server_message=%s\n", op, wsErr.Status, wsErr.ErrorCode, wsErr.ServerMessage)
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Printf("  %s: hết thời gian chờ, chưa rõ lệnh đã vào sàn hay chưa\n", op)
	default:
		fmt.Printf("  %s: lỗi: %v\n", op, err)
	}
}

// floorPrice lấy giá sàn hôm nay từ master data (API này phân trang toàn bộ mã nên hơi nặng).
func floorPrice(d *ssi.Data, symbol string) float64 {
	rows, err := d.MarketData.GetMasterData()
	if err != nil {
		log.Fatalf("Không lấy được master data: %v", err)
	}
	for _, r := range rows {
		if r.Symbol == symbol && r.Floor > 0 {
			return r.Floor
		}
	}
	log.Fatalf("Master data không có giá sàn của %s", symbol)
	return 0
}

// confirmRealOrders in cảnh báo và chỉ cho đi tiếp khi người dùng gõ đúng YES.
func confirmRealOrders(what string) bool {
	fmt.Printf("\nCẢNH BÁO: %s.\nGõ YES để tiếp tục: ", what)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if strings.TrimSpace(line) != "YES" {
		fmt.Println("Đã hủy, không gửi lệnh nào.")
		return false
	}
	return true
}

type appConfig struct {
	ClientID          string `json:"client_id"`
	APIKey            string `json:"api_key"`
	APISecret         string `json:"api_secret"`
	PrivateKey        string `json:"private_key"`
	OTP               string `json:"otp"`
	EquityAccount     string `json:"equity_account"`
	DerivativeAccount string `json:"derivative_account"`
	LogLevel          string `json:"log_level"`
}

// loadConfig đọc config.json và dừng ngay khi thiếu trường bắt buộc (không có giá trị mặc định).
func loadConfig() (*ssi.Config, *appConfig) {
	for _, path := range []string{"../config.json", "config.json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var app appConfig
		if err := json.Unmarshal(data, &app); err != nil {
			log.Fatalf("%s không phải JSON hợp lệ", path)
		}
		mustHave("client_id", app.ClientID)
		mustHave("api_key", app.APIKey)
		mustHave("api_secret", app.APISecret)

		config := ssi.NewConfig(app.ClientID)
		config.APIKey = app.APIKey
		config.APISecret = app.APISecret
		config.PrivateKey = app.PrivateKey
		if app.LogLevel != "" {
			config.LogLevel = app.LogLevel
		}
		return config, &app
	}
	log.Fatal("Không tìm thấy config.json (../config.json hoặc config.json). Xem ../config.example.json")
	return nil, nil
}

func mustHave(field, value string) {
	if value == "" || strings.HasPrefix(value, "YOUR_") {
		log.Fatalf("Thiếu cấu hình %q trong config.json", field)
	}
}

// maskAccount che số tài khoản khi in ra màn hình/log: giữ 2 ký tự đầu và 2 ký tự cuối.
func maskAccount(acc string) string {
	if len(acc) <= 4 {
		return "****"
	}
	return acc[:2] + strings.Repeat("*", len(acc)-4) + acc[len(acc)-2:]
}

// ── Token cache helper ──────────────────────────────────────────────────────

const sharedTokenFile = "../shared_token.json"
const tokenCacheFile = "token_cache.json"

func loadToken() *auth.Token {
	for _, file := range []string{sharedTokenFile, tokenCacheFile} {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var token auth.Token
		if err := json.Unmarshal(data, &token); err != nil {
			continue
		}
		if token.AccessToken != "" {
			return &token
		}
	}
	return nil
}

func saveToken(token *auth.Token) {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		log.Printf("Lỗi khi serialize token: %v", err)
		return
	}
	if err := os.WriteFile(tokenCacheFile, data, 0600); err != nil {
		log.Printf("Lỗi khi lưu token: %v", err)
		return
	}
	fmt.Printf("Token đã lưu vào %s\n", tokenCacheFile)
}

// ensureAuth dùng token cache nếu còn hạn, refresh nếu được, còn không thì đăng nhập bằng OTP.
func ensureAuth(a *ssi.Auth, otp string) {
	if token := loadToken(); token != nil {
		a.TokenManager.SetToken(token)

		if !a.TokenManager.IsTokenExpired() {
			fmt.Println("Token còn hạn, dùng token từ file.")
			return
		}

		if !a.TokenManager.IsRefreshTokenExpired() {
			fmt.Println("Access token hết hạn, đang refresh...")
			newToken, err := a.Refresh()
			if err != nil {
				log.Printf("Refresh thất bại (%v), đang authenticate lại...", err)
			} else {
				saveToken(newToken)
				fmt.Println("Refresh token thành công.")
				return
			}
		}
	}

	mustHave("otp", otp)
	fmt.Println("Không có token hợp lệ, đang authenticate...")
	newToken, err := a.Authenticate(otp)
	if err != nil {
		log.Fatalf("Authenticate thất bại: %v", err)
	}
	saveToken(newToken)
	fmt.Println("Authenticate thành công.")
}
