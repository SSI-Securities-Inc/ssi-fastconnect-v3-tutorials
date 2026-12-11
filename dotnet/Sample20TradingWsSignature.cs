// Sample 20 — Chu ky Trading WebSocket (SignatureEncoding) va loi 401006 / 401008 / 401013
// Hieu SignatureEncoding cua trading WebSocket va cach doc loi chu ky khi server tu choi.
// Sample nay KHONG ket noi, KHONG ky, KHONG dung private key, KHONG dat lenh, khong can config.json/Auth.
// Lenh that qua trading WebSocket do nguoi co tham quyen duyet (xem sample 17 cua cac ngon ngu khac).
//
// Luong:
//   1. Cac gia tri SignatureEncoding: auto / hex / base64 (doc gia tri mac dinh tu TradingWsOptions)
//   2. Dung TradingWsError gia cho 401006 / 401008 / 401013 va doc Status, ErrorCode, ServerMessage
//   3. Phan biet voi loi khong phai chu ky (429) va goi y khi dang dung base64
//   4. Huong xu ly an toan (chi in ra, khong co code gui lai lenh)
//
// Gioi han .NET: TradingWsProtocol.Unwrap la internal nen khong goi duoc nhu Python/Node/Go. Sample tu dung
// TradingWsError mo phong (ctor public) va phan loai theo ErrorCode, khong theo text.
//
// Luu y SDK 3.4.2:
//   - "auto" nay ky hex ngay (truoc 3.4.2 ky base64 roi gui lai hex); moi che do deu KHONG gui lai khi bi tu choi.
//   - Chi lenh ghi (order.*, fco.*) moi duoc ky; query.* khong ky.
//   - Voi ServerMessage that, che day so dai truoc khi in (sample dung du lieu gia nen khong can).

using SsiSdk;

public static class Sample20TradingWsSignature
{
    // Ten ma chu ky, hoac null neu khong phai ma chu ky.
    // SignatureMismatch va SignatureInvalid cung gia tri 401013: chi viet MOT case (viet ca hai bi loi CS0152).
    private static string? SignatureName(string errorCode) =>
        int.TryParse(errorCode, out var code)
            ? code switch
            {
                ServerErrorCode.SignatureMissing => "SignatureMissing",
                ServerErrorCode.SignatureBodyEmpty => "SignatureBodyEmpty",
                ServerErrorCode.SignatureMismatch => "SignatureMismatch",
                _ => null,
            }
            : null;

    private static void Read(TradingWsError e) =>
        Console.WriteLine($"  Status={e.Status} ErrorCode={e.ErrorCode} ({SignatureName(e.ErrorCode) ?? "khong phai ma chu ky"})\n    ServerMessage: {e.ServerMessage}");

    public static Task RunAsync()
    {
        // --- Buoc 1: Cac gia tri SignatureEncoding ---
        Console.WriteLine("--- SignatureEncoding ---");
        Console.WriteLine($"  \"auto\"    mac dinh (TradingWsOptions: \"{new TradingWsOptions().SignatureEncoding}\"), ky hex (khuyen nghi)");
        Console.WriteLine("  \"hex\"     nhu \"auto\"");
        Console.WriteLine("  \"base64\"  server kiem hex nen thuong bi tu choi");
        Console.WriteLine("  Cach dung khi mo trading WS: new TradingWsOptions { SignatureEncoding = \"auto\" }");

        // --- Buoc 2: Doc loi chu ky 401006 / 401008 / 401013 (TradingWsError mo phong) ---
        Console.WriteLine("\n--- Loi chu ky (TradingWsError mo phong) ---");
        foreach (var code in new[] { "401006", "401008", "401013" })
        {
            Read(new TradingWsError(401, code, "Signature rejected (du lieu gia)"));
        }

        // --- Buoc 3: Phan biet voi loi khac, va goi y khi dang dung base64 ---
        Console.WriteLine("\n--- Phan biet ---");
        Read(new TradingWsError(429, "429", "Too many requests (du lieu gia)"));
        Console.WriteLine("  -> khong phai loi chu ky, xu ly theo loai loi khac (xem sample 18)");
        Console.WriteLine("\n  Neu loi 401013 xay ra khi dang ky base64: server kiem hex, chuyen sang \"auto\" hoac \"hex\".");

        // --- Buoc 4: Huong xu ly an toan khi bi tu choi chu ky ---
        Console.WriteLine("\n--- Huong xu ly an toan ---");
        Console.WriteLine("  1. KHONG tu gui lai lenh: lenh co the da duoc tao ben server.");
        Console.WriteLine("  2. Tra so lenh truoc: QueryOrderBookAsync(fromDate, toDate) (bat buoc tu 3.4.2, dang YYYY/MM/DD) theo symbol, doi chieu ClientRequestId.");
        Console.WriteLine("  3. Kiem Config.PrivateKey dung la khoa da dang ky cho API key (khong in khoa ra).");
        Console.WriteLine("  4. Neu dang dung base64 thi chuyen sang auto/hex.");
        Console.WriteLine("  Quyet dinh dat lai lenh thuoc nguoi co tham quyen.");
        return Task.CompletedTask;
    }
}
