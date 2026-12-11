// Sample 16 — Quan ly subscription tren mot ket noi streaming
// Theo doi ket noi (OnConnection), subscribe ca san (board) va ro chi so, xem server dang giu
// topic nao (ListSubscriptionAsync), roi huy (UnsubscribeBoardAsync, UnsubscribeAllAsync).
// Chi du lieu thi truong, khong can OTP hay tai khoan. Board co the tao hang nghin message/giay
// nen chi dem; callback chay tren task cua SDK, giu ngan. Chay khoang 30 giay roi tu ngat.

using System.Collections.Concurrent;
using SsiSdk;

public static class Sample16StreamingAdvanced
{
    public static async Task RunAsync()
    {
        var config = SampleConfig.Create();
        using var auth = new AuthClient(config);
        await AuthHelper.EnsureAuthAsync(auth); // Khong can OTP cho market data

        using var stream = new StreamClient(auth);
        var ws = stream.Streaming;
        var counts = new ConcurrentDictionary<string, int>();

        // --- Buoc 1: Dang ky callback truoc khi connect ---
        ws.OnConnection = e =>
            Console.WriteLine($"  [CONN] {e.State} (reconnect #{e.ReconnectCount})" +
                              (e.Error is null ? "" : $" loi: {e.Error.GetType().Name}"));
        ws.OnData = msg => counts.AddOrUpdate(msg.GetType().Name, 1, (_, n) => n + 1);

        // --- Buoc 2: Ket noi va xem trang thai ---
        await stream.ConnectAsync();
        Console.WriteLine($"IsConnected={ws.IsConnected} ReconnectCount={ws.ReconnectCount} LastError={ws.LastError?.GetType().Name ?? "khong"}");

        // --- Buoc 3: Subscribe ca san HNX va cac ma thanh phan VN30 ---
        await ws.SubscribeBoardAsync([Board.HNX]);
        await ws.SubscribeIndexAsync(["VN30"]);

        // --- Buoc 4: Lang nghe 30 giay ---
        Console.WriteLine("\nDang lang nghe 30 giay...");
        try
        {
            await stream.WaitAsync(30_000); // so mili-giay, khong phai TimeSpan
        }
        catch (OperationCanceledException) { }
        foreach (var (name, n) in counts.OrderBy(kv => kv.Key))
            Console.WriteLine($"  {name,-24}: {n}");

        // --- Buoc 5: Server dang giu nhung topic nao ---
        var subs = await ws.ListSubscriptionAsync(timeoutMs: 5000);
        foreach (var (channel, topics) in subs)
            Console.WriteLine($"  {channel}: {topics.Count} topic -> {string.Join(", ", topics.Take(5))}");

        // --- Buoc 6: Huy tung phan roi huy tat ca ---
        await ws.UnsubscribeBoardAsync([Board.HNX]); // board nang nhat: huy truoc
        var removed = await ws.UnsubscribeAllAsync();
        Console.WriteLine($"UnsubscribeAll da huy {removed.Values.Sum(v => v.Count)} topic");

        stream.Disconnect();
        Console.WriteLine($"IsConnected={ws.IsConnected}");
    }
}
