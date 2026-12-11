// Sample 14 — Dat roi huy nhieu lenh trong 1 request (Batch Orders)
// CANH BAO: DAT LENH THAT. Moi lenh la LO mua SSI tai GIA SAN (xa thi truong), phai go YES moi gui.
//
// Luong:
//   1. Lay gia san SSI tu master data
//   2. Dung 3 lenh LO mua, moi lenh co ClientRequestId rieng (<= 20 ky tu)
//   3. PlaceBatchOrdersAsync -> doc ket qua TUNG lenh
//   4. CancelBatchOrdersAsync cac lenh vua dat thanh cong (theo OrderId)
//
// Luu y: toi da Config.MaxBatchOrders lenh / batch (mac dinh 20), SDK tu choi lo lon hon; 1 lenh sai
// co the lam ca batch bi tu choi; SDK khong tu retry. ClientRequestId da dung trong ngay ->
// DuplicateRequestException (HTTP 409), lenh goc co the dang nam tren san, kiem tra so lenh truoc khi
// lam gi them. Neu dung giua chung sau khi da dat, vao so lenh huy tay.

using SsiSdk;
using SsiSdk.Models;

public static class Sample14BatchOrders
{
    public static async Task RunAsync()
    {
        SampleConfig.EnsureConfigured();
        var config = SampleConfig.Create();
        using var auth = new AuthClient(config);
        await AuthHelper.EnsureAuthAsync(auth, SampleConfig.Otp);

        var trading = new TradingClient(auth);
        var data = new DataClient(auth);
        var account = SampleConfig.AccountNo;
        // --- Buoc 1: Gia san SSI tu master data ---
        var master = await data.MarketData.GetMasterDataAsync();
        var floor = master.FirstOrDefault(m => m.Symbol == "SSI")?.Floor ?? 0m;
        if (floor <= 0)
        {
            Console.WriteLine("Khong co gia san SSI, dung lai, khong dat lenh.");
            return;
        }
        Console.WriteLine($"Gia san SSI: {floor:N0}");

        Console.Write("Se dat 3 lenh LO mua SSI x100 THAT. Go YES de tiep tuc: ");
        if (!string.Equals(Console.ReadLine()?.Trim(), "YES", StringComparison.Ordinal))
        {
            Console.WriteLine("Da huy, khong dat lenh.");
            return;
        }
        // --- Buoc 2: Dung 3 lenh LO mua ---
        var tag = Guid.NewGuid().ToString("N")[..8];
        var items = Enumerable.Range(1, 3)
            .Select(i => new BatchPlaceOrderItem(
                account, "SSI", OrderSide.Buy, 100, floor, OrderType.LO,
                ClientRequestId: $"t14-{tag}-{i}")) // <= 20 ky tu
            .ToList();
        // --- Buoc 3: Dat batch ---
        Console.WriteLine($"\n--- PlaceBatchOrdersAsync ({SampleConfig.MaskAccount(account)}) ---");
        var placed = await trading.Trading.PlaceBatchOrdersAsync(items);
        Console.WriteLine($"Batch ID: {placed.BatchRequestId}");
        foreach (var r in placed.Results)
        {
            Console.WriteLine(r.Success
                ? $"  OK   {r.ClientRequestId} orderId={r.OrderId} status={r.Status}"
                : $"  FAIL {r.ClientRequestId} code={r.ErrorCode} msg={r.ErrorMessage}");
        }
        // --- Buoc 4: Huy batch cac lenh dat thanh cong ---
        // Moi item: AccountNo + DUNG MOT trong OrderId / ClientRequestId.
        var cancels = placed.Results.Where(r => r.Success && !string.IsNullOrEmpty(r.OrderId))
            .Select(r => new BatchCancelOrderItem(account, OrderId: r.OrderId)).ToList();
        if (cancels.Count > 0)
        {
            Console.WriteLine("\n--- CancelBatchOrdersAsync ---");
            var cancelled = await trading.Trading.CancelBatchOrdersAsync(cancels);
            foreach (var r in cancelled.Results)
            {
                Console.WriteLine($"  {(r.Success ? "OK  " : "FAIL")} orderId={r.OrderId} status={r.Status} {r.ErrorCode}".TrimEnd());
            }
        }
        // --- Response Summary ---
        Console.WriteLine("\n[Response] placed_ok|placed_fail|cancel_requested");
        Console.WriteLine($"{placed.Results.Count(r => r.Success)}|{placed.Results.Count(r => !r.Success)}|{cancels.Count}");
    }
}
