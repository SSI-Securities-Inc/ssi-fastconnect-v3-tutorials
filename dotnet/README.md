# FastConnect .NET SDK Samples

## Cấu hình (`config.json` / `SampleConfig.cs`)

Tự động đọc thông tin từ `config.json` tại thư mục gốc dự án (`../../config.json` hoặc từ `AppContext.BaseDirectory`).

1. Tạo tệp `config.json` tại thư mục gốc dự án (nếu chưa có):
   ```bash
   cp ../config.example.json ../config.json
   ```
2. Điền các tham số API vào `config.json` hoặc sửa trực tiếp trong `dotnet/SampleConfig.cs`.

## Chạy từng Sample

```bash
cd dotnet

# Chay sample cu the
dotnet run -- 01    # Auth & Request/Verify OTP
dotnet run -- 02    # Index List
dotnet run -- 03    # OHLC
dotnet run -- 04    # Securities
dotnet run -- 05    # Balance
dotnet run -- 06    # Limit Order
dotnet run -- 07    # Market Order
dotnet run -- 08    # Order Status
dotnet run -- 09    # Cancel Order
dotnet run -- 10    # WebSocket Data
dotnet run -- 11    # WebSocket Trading
dotnet run -- 12    # MA Cross Auto Trade
dotnet run -- 13    # Lệnh điều kiện FCO
dotnet run -- 14    # Đặt/hủy nhiều lệnh (batch)
dotnet run -- 15    # Vị thế T1/T2 & PPMMR
dotnet run -- 16    # Quản lý subscription (board, index)
dotnet run -- 17    # Trading WebSocket
dotnet run -- 18    # Bắt lỗi SDK, đọc RetryAfterMs
dotnet run -- 19    # Sự kiện doanh nghiệp (corporate actions)
dotnet run -- 20    # Trading WS SignatureEncoding và lỗi 401006/401008/401013 (không mạng)
dotnet run -- 21    # Tải file OHLC Parquet vào thư mục tạm (API thật)
dotnet run -- 22    # subscribe-with-ack trading WS (thật, chỉ đọc)
dotnet run -- 23    # Topic filter là danh sách mã nối bằng '-' (hàm thuần, không mạng)
```

Sample 06, 07, 09, 13, 14 đặt lệnh THẬT: chỉ chạy trên tài khoản thử nghiệm (sample 14 hỏi gõ `YES` trước khi gửi). Sample 17 chỉ đọc (query và nghe sự kiện lệnh, không đặt/hủy). Sample 20-23 không đặt, sửa hay hủy lệnh: sample 20 và 23 không dùng mạng và không cần `config.json`; sample 21 và 22 gọi API thật nên cần `config.json`.

## Sample 20-23 (SDK 3.4.2)

- Sample 20: không mạng, không cần `config.json`. Dựng `TradingWsError` mô phỏng và phân loại theo `ErrorCode`, vì .NET không có `Unwrap` công khai (`TradingWsProtocol.Unwrap` là internal), nên minh họa yếu hơn Python/Node/Go.
- Sample 21: gọi API thật qua `DownloadOhlcByDateAsync` và `DownloadOhlcDailyHistoryAsync`; file ghi vào `<thư mục tạm>/ssi_ohlc` và không tự xóa; chưa kiểm với server thật.
- Sample 22: Trading WS thật, `SubscribeOrderEventsWithAckAsync`, chỉ đọc; cần token có scope trading WS và `equity_account`; chưa kiểm với server thật.
- Sample 23: `Topic.Build` / `Topic.BuildMany`, hàm thuần, không mạng, không cần `config.json`.

## Cập nhật SDK 3.4.2

- SDK được pin bản 3.4.2 qua NuGet: `FastConnectSamples.csproj` có `<PackageReference Include="SSIDeveloper.FastConnect.Sdk" Version="3.4.2" />` (namespace vẫn là `SsiSdk`, `using` không đổi). Lệnh cài tương đương: `dotnet add package SSIDeveloper.FastConnect.Sdk --version 3.4.2` (theo `AGENT.md` của SDK).
- Muốn dùng SDK build từ source: thay dòng `PackageReference` bằng `<ProjectReference Include="<đường dẫn tới>\ssi-sdk-dotnet\src\SsiSdk\SsiSdk.csproj" />` (đường dẫn tương đối phải đúng trên máy bạn).
- Lưu ý: bản 3.4.2 và các tính năng mới của nó chưa được kiểm với server SSI thật; sample 21 và 22 gọi API thật nhưng chưa kiểm với server thật. Chưa kiểm `dotnet restore` từ NuGet thật trong repo này (chỉ kiểm với nguồn local).
- 3 thay đổi mặc định ảnh hưởng code cũ: (1) GET tự retry 502/503/504, lỗi kết nối và timeout tối đa 3 lần (`Config.MaxGetRetries`, 0 để tắt; mỗi GET khi server lỗi tạm có thể chờ thêm tới 15 s); (2) Data API fail closed: body có `code` khác 200/204 nay ném `ApiException`, không còn trả danh sách rỗng; (3) chữ ký trading WS `auto` luôn ký hex và không gửi lại, lỗi 401006/401008/401013 ném `TradingWsError` ngay.
- 403 nay là `ForbiddenException` (con của `AuthenticationException`): đặt `catch` của nó trước `AuthenticationException`.

Khóa config tùy chọn (không bắt buộc, thiếu thì sample tương ứng bỏ qua phần đó): `fco_code` (mã xác nhận cho lệnh FCO, Sample 13), `derivative_account` (tài khoản phái sinh, Sample 15).

## Danh sach sample

| # | File | Mo ta |
|---|------|-------|
| 01 | Sample01Auth.cs | Xac thuc, yeu cau & xac thuc OTP (Push Smart OTP / OTP 6 so), lay token & kiem tra tai khoan |
| 02 | Sample02IndexList.cs | Lay danh sach chi so thi truong |
| 03 | Sample03Ohlc.cs | Lay du lieu K-line (OHLC) nhieu timeframe, lay het cac trang (IterOhlcAsync / GetOhlcAllAsync); 1week/1month khong ho tro |
| 04 | Sample04Securities.cs | Lay danh sach co phieu theo san/index & Master Data |
| 05 | Sample05Balance.cs | So du tai khoan, suc mua, vi the |
| 06 | Sample06LimitOrder.cs | Dat lenh Limit (LO) mua/ban |
| 07 | Sample07MarketOrder.cs | Dat lenh Market (MP) |
| 08 | Sample08OrderStatus.cs | Theo doi trang thai lenh (polling) |
| 09 | Sample09CancelOrder.cs | Huy lenh dang mo |
| 10 | Sample10WebsocketData.cs | WebSocket du lieu thi truong real-time |
| 11 | Sample11WebsocketTrading.cs | WebSocket trang thai lenh real-time |
| 12 | Sample12MaCrossAutoTrade.cs | MA Cross + WebSocket auto trade |
| 13 | Sample13FcoOrder.cs | Dat & quan ly lenh dieu kien FCO (GTD, Stop, Trailing Stop, OCO, Bull Bear), lich su trang thai, `code` OTP tuy chon |
| 14 | Sample14BatchOrders.cs | Dat 3 lenh LO mua SSI tai gia san trong 1 request roi huy ca lo; ket qua tung lenh; hoi go YES (lenh THAT) |
| 15 | Sample15PositionsPpmmr.cs | Vi the co phieu T1/T2, PPMMR Equity & phai sinh (chi doc) |
| 16 | Sample16StreamingAdvanced.cs | Quan ly subscription: OnConnection, SubscribeBoard (HNX) + SubscribeIndex (VN30), ListSubscription, UnsubscribeBoard/UnsubscribeAll; khong can OTP/tai khoan |
| 17 | Sample17TradingWs.cs | Trading WebSocket (namespace SsiSdk): query + su kien lenh, chi doc |
| 18 | Sample18ErrorHandling.cs | Bat loi SDK khi goi API doc: RateLimitException (RetryAfterMs), ValidationException, ForbiddenException (truoc AuthenticationException), ApiException; chi goi market data |
| 19 | Sample19CorporateActions.cs | Su kien doanh nghiep (co tuc, thuong, quyen mua) hom nay va khoang ngay qua khu <= 5 ngay, loc ma/ngon ngu (chi doc) |
| 20 | Sample20TradingWsSignature.cs | TradingWsOptions.SignatureEncoding va loi chu ky 401006/401008/401013 (TradingWsError mo phong); khong mang, khong dat lenh |
| 21 | Sample21OhlcFileDownload.cs | Tai file OHLC Parquet (1m/15m/1d) vao thu muc tam: ten file, period, AlreadyExisted; API that, chua kiem voi server that |
| 22 | Sample22SubscribeWithAck.cs | SubscribeOrderEventsWithAckAsync tren trading WS that, chi doc; chua kiem voi server that |
| 23 | Sample23TopicFilterList.cs | Topic.Build/BuildMany voi danh sach ma noi bang '-'; ham thuan, khong mang |
