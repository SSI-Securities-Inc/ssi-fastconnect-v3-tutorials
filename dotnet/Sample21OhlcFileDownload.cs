// Sample 21 — Tai file OHLC (Parquet) ve dia
// Tai lich su OHLC dang file Parquet ve dia (khac GetOhlc* tra du lieu trong bo nho).
//
// Luong:
//   1. Xac thuc (du lieu thi truong khong can OTP, nhu sample 03)
//   2. Goi ham tai: SDK tu xin link roi tai file ve thu muc dich
//   3. Nhan List<OhlcFile>: Path, ky phu, SizeBytes, AlreadyExisted
//   4. Goi lai thi file co san duoc dung lai, khong tai lai
//   5. Tai toan bo lich su nen ngay
//
// Luu y SDK 3.4.2:
//   - Timeframe chi 1m / 15m (nen ngay dung DownloadOhlcDailyHistoryAsync). Ngay dang YYYY/MM/DD, khong o tuong lai
//     (gio UTC+7), sai thi nem ValidationException. Khong co du lieu thi tra danh sach rong.
//   - File 1m phu ca tuan Thu Hai-CN, file 15m phu ca thang, file 1d la toan bo lich su. SDK khong doc Parquet,
//     ban tu loc theo ngay. Tinh nang nay SDK ghi nhan la chua kiem voi server that.
//   - Link tai do SDK tu xin va dung noi bo; sample khong in link hay token.

using SsiSdk;
using SsiSdk.Models;

public static class Sample21OhlcFileDownload
{
    private const string Symbol = "SSI";

    private static void Show(List<OhlcFile> files)
    {
        if (files.Count == 0) Console.WriteLine("  Khong co du lieu");
        foreach (var f in files)
        {
            Console.WriteLine($"  {Path.GetFileName(f.Path)} | ky: {f.PeriodStart?.ToString("yyyy-MM-dd") ?? "null"}..{f.PeriodEnd?.ToString("yyyy-MM-dd") ?? "null"} | {f.SizeBytes} bytes | AlreadyExisted={f.AlreadyExisted}");
        }
    }

    public static async Task RunAsync()
    {
        var config = SampleConfig.Create();
        using var auth = new AuthClient(config);
        await AuthHelper.EnsureAuthAsync(auth);

        var md = new DataClient(auth).MarketData;
        var destDir = Path.Combine(Path.GetTempPath(), "ssi_ohlc"); // thu muc tam cua he dieu hanh, khong tu xoa
        Console.WriteLine($"Thu muc luu file: {destDir}");

        // --- Buoc 1: Nen 1 phut, mot ngay (2025/12/01 la Thu Hai, file phu ca tuan) ---
        Console.WriteLine($"\n--- Nen 1 phut {Symbol}, ngay 2025/12/01 ---");
        Show(await md.DownloadOhlcByDateAsync(Symbol, Timeframe.Minute1, "2025/12/01", destDir));

        // --- Buoc 2: Nen 15 phut, mot ngay (file phu ca thang) ---
        Console.WriteLine($"\n--- Nen 15 phut {Symbol}, ngay 2025/11/20 ---");
        Show(await md.DownloadOhlcByDateAsync(Symbol, Timeframe.Minute15, "2025/11/20", destDir));

        // --- Buoc 3: Goi lai buoc 1: file co san nen AlreadyExisted=true, khong tai lai ---
        // Muon tai moi thi truyen overwrite: true.
        Console.WriteLine("\n--- Goi lai nen 1 phut (overwrite mac dinh false) ---");
        Show(await md.DownloadOhlcByDateAsync(Symbol, Timeframe.Minute1, "2025/12/01", destDir));

        // --- Buoc 4: Toan bo lich su nen ngay (ky la null, file ten <SYMBOL>.parquet) ---
        Console.WriteLine($"\n--- Lich su nen ngay {Symbol} ---");
        Show(await md.DownloadOhlcDailyHistoryAsync(Symbol, destDir));

        Console.WriteLine("\nSDK khong doc Parquet: tu doc bang thu vien Parquet neu can (khong bat buoc).");
    }
}
