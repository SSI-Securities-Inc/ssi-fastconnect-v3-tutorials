// Sample 15 — Vi the (T1/T2 mua & ban) & suc mua PPMMR. Chi DOC du lieu, khong dat lenh.
//
// Luong:
//   1. GetEquityPositionsAsync: so luong, ban duoc, KL cho ve T1/T2 (ca mua lan ban)
//   2. GetEquityPpmmrAsync: suc mua, ty le margin, tien mua/ban T0/T1/T2
//   3. Phai sinh (neu config.json co "derivative_account"): vi the + PPMMR
//
// Luu y: T1/T2BuyQuantity, T1/T2SellQuantity la KHOI LUONG co phieu cho ve; BuyT0/T1/T2,
// SellT0/T1/T2 cua PPMMR la SO TIEN (VND). PurchasingPower thay cho PurchasePower (deprecated).

using SsiSdk;

public static class Sample15PositionsPpmmr
{
    public static async Task RunAsync()
    {
        SampleConfig.EnsureConfigured();
        var config = SampleConfig.Create();
        using var auth = new AuthClient(config);
        await AuthHelper.EnsureAuthAsync(auth, SampleConfig.Otp);

        var trading = new TradingClient(auth);
        var account = SampleConfig.AccountNo;
        // --- Buoc 1: Vi the co phieu ---
        Console.WriteLine($"--- Vi the co phieu ({SampleConfig.MaskAccount(account)}) ---");
        var positions = await trading.Portfolio.GetEquityPositionsAsync(account) ?? []; // null = chua co vi the
        foreach (var p in positions)
        {
            Console.WriteLine(
                $"  {p.Symbol,-8} SL={p.Quantity} ban duoc={p.SellableQuantity} gia von={p.CostPrice:N0}" +
                $" | mua T1/T2={p.T1BuyQuantity}/{p.T2BuyQuantity} | ban T1/T2={p.T1SellQuantity}/{p.T2SellQuantity}");
        }
        // --- Buoc 2: PPMMR co phieu ---
        Console.WriteLine("\n--- PPMMR co phieu ---");
        var ppmmr = await trading.Portfolio.GetEquityPpmmrAsync(account);
        if (ppmmr is not null)
        {
            Console.WriteLine($"  Suc mua (PurchasingPower): {ppmmr.PurchasingPower:N0} | Ty le margin: {ppmmr.MarginRatio}");
            Console.WriteLine($"  Tien mua T0/T1/T2: {ppmmr.BuyT0:N0} / {ppmmr.BuyT1:N0} / {ppmmr.BuyT2:N0}");
            Console.WriteLine($"  Tien ban T0/T1/T2: {ppmmr.SellT0:N0} / {ppmmr.SellT1:N0} / {ppmmr.SellT2:N0}");
        }
        // --- Buoc 3: Phai sinh (tuy chon) ---
        var derivAccount = SampleConfig.DerivativeAccount;
        if (derivAccount is not null)
        {
            Console.WriteLine($"\n--- Phai sinh ({SampleConfig.MaskAccount(derivAccount)}) ---");
            var all = await trading.Portfolio.GetDerivativePositionsAsync(derivAccount);
            var open = all?.OpenPositions ?? [];
            Console.WriteLine($"  Vi the mo: {open.Count} | dong: {all?.ClosedPositions.Count ?? 0}");
            foreach (var d in open)
            {
                Console.WriteLine($"  {d.Symbol,-12} long={d.Long} short={d.Short} net={d.Net} floating P/L={d.FloatingPL:N0}");
            }
            var dp = await trading.Portfolio.GetDerivativePpmmrAsync(derivAccount);
            if (dp is not null) Console.WriteLine($"  So du: {dp.AccountBalance:N0} | Tong P/L: {dp.TotalPL:N0} | Rut duoc: {dp.WithdrawableSSI:N0}");
        }
        else Console.WriteLine("\n--- Phai sinh: bo qua (config.json chua co \"derivative_account\") ---");
        // --- Response Summary ---
        Console.WriteLine("\n[Response] equity_positions|purchasing_power|margin_ratio");
        Console.WriteLine($"{positions.Count}|{ppmmr?.PurchasingPower}|{ppmmr?.MarginRatio}");
    }
}
