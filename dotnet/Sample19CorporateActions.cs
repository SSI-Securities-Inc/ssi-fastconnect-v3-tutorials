// Sample 19 — Su kien doanh nghiep (Corporate actions)
// Xem co tuc, co phieu thuong, quyen mua... cua cac ma. Chi DOC du lieu, khong dat lenh.
//
// Luong:
//   1. GetCorporateActionsAsync(): su kien cua HOM NAY (theo ngay cua may ban)
//   2. GetCorporateActionsHistoricalAsync(from, to): su kien trong mot khoang ngay o qua khu
//   3. Loc theo ma (symbol) va ngon ngu ("vn" / "en")
//
// Luu y:
//   - SDK tu lay het cac trang, khong can tu phan trang.
//   - Moi truong la chuoi dung nhu server gui: ngay dang YYYY/MM/DD, ratio khong duoc parse,
//     truong server de trong la "".
//   - Moi lan goi Historical toi da 5 ngay; qua thi SDK bao ValidationException ngay tai client:
//     hay chia nho khoang ngay.

using SsiSdk;

public static class Sample19CorporateActions
{
    private const string DateFmt = "yyyy/MM/dd";

    public static async Task RunAsync()
    {
        var config = SampleConfig.Create();
        using var auth = new AuthClient(config);
        await AuthHelper.EnsureAuthAsync(auth);

        var data = new DataClient(auth);

        // --- Buoc 1: Su kien cua hom nay ---
        Console.WriteLine("--- Su kien doanh nghiep hom nay ---");
        var todayActions = await data.MarketData.GetCorporateActionsAsync();
        Console.WriteLine($"Tong so su kien: {todayActions.Count}");
        foreach (var a in todayActions.Take(5))
            Console.WriteLine($"  {a.Symbol} | GDKHQ: {(string.IsNullOrEmpty(a.ExrightDate) ? "-" : a.ExrightDate)} | Chot: {(string.IsNullOrEmpty(a.RecordDate) ? "-" : a.RecordDate)} | Ty le: {(string.IsNullOrEmpty(a.Ratio) ? "-" : a.Ratio)} | {a.EventTitle}");

        // --- Buoc 2: Su kien trong 5 ngay gan nhat ---
        var now = DateTime.Now;
        var fromDate = now.AddDays(-4).ToString(DateFmt);
        var toDate = now.ToString(DateFmt);
        Console.WriteLine($"\n--- Su kien tu {fromDate} den {toDate} ---");
        var rangeActions = await data.MarketData.GetCorporateActionsHistoricalAsync(fromDate, toDate);
        Console.WriteLine($"Tong so su kien: {rangeActions.Count}");
        foreach (var a in rangeActions.Take(5))
            Console.WriteLine($"  {a.Symbol} | GDKHQ: {(string.IsNullOrEmpty(a.ExrightDate) ? "-" : a.ExrightDate)} | Chot: {(string.IsNullOrEmpty(a.RecordDate) ? "-" : a.RecordDate)} | Ty le: {(string.IsNullOrEmpty(a.Ratio) ? "-" : a.Ratio)} | {a.EventTitle}");

        // --- Buoc 3: Loc theo ma, tra tieu de bang tieng Anh ---
        Console.WriteLine("\n--- Su kien cua ma SSI (tieng Anh) ---");
        var ssiActions = await data.MarketData.GetCorporateActionsHistoricalAsync(fromDate, toDate, "SSI", "en");
        Console.WriteLine($"Tong so su kien: {ssiActions.Count}");
        foreach (var a in ssiActions.Take(5))
            Console.WriteLine($"  {a.Symbol} | GDKHQ: {(string.IsNullOrEmpty(a.ExrightDate) ? "-" : a.ExrightDate)} | Chot: {(string.IsNullOrEmpty(a.RecordDate) ? "-" : a.RecordDate)} | Ty le: {(string.IsNullOrEmpty(a.Ratio) ? "-" : a.Ratio)} | {a.EventTitle}");

        // --- Response Summary ---
        Console.WriteLine("\n[Response] today_count|range_count|ssi_range_count");
        Console.WriteLine($"{todayActions.Count}|{rangeActions.Count}|{ssiActions.Count}");
    }
}
