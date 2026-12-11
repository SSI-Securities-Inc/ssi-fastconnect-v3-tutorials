// Sample 22 — Subscribe co ack (Trading WebSocket)
// subscribe thuong chi gui frame, khong biet server nhan hay tu choi. Ban *WithAckAsync cho server bao lai (ack)
// va tra SubscribeAckResult. Sample chi subscribe su kien lenh cua 1 tai khoan, KHONG dat lenh.
// Can token co scope trading WebSocket (nhu sample 17); thieu scope thi server tu choi.
//
// Luong:
//   1. Ket noi TradingWs.ConnectAsync(auth)
//   2. SubscribeOrderEventsWithAckAsync(account) va cho ack
//   3. In ket qua ack: Status, Subscribed, Partial, Rejected, Unparsed
//   4. UnsubscribeAllEventsAsync roi dong socket (await using)

using SsiSdk;

public static class Sample22SubscribeWithAck
{
    public static async Task RunAsync()
    {
        SampleConfig.EnsureConfigured();
        var config = SampleConfig.Create();
        using var auth = new AuthClient(config);
        await AuthHelper.EnsureAuthAsync(auth, SampleConfig.Otp);

        try
        {
            // --- Buoc 1: Ket noi trading WebSocket ---
            await using var ws = await TradingWs.ConnectAsync(auth);
            Console.WriteLine($"Da ket noi trading WebSocket. Tai khoan: {SampleConfig.MaskAccount(SampleConfig.AccountNo)}");

            // --- Buoc 2: Subscribe su kien lenh va cho ack (timeout mac dinh cua client) ---
            var result = await ws.SubscribeOrderEventsWithAckAsync(SampleConfig.AccountNo);

            // --- Buoc 3: In ket qua ack ---
            Console.WriteLine($"  status     : {result.Status}");
            Console.WriteLine($"  subscribed : {result.Subscribed}");
            Console.WriteLine($"  partial    : {result.Partial}");
            foreach (var r in result.Rejected) Console.WriteLine($"  rejected   : {r.Category} x {r.Count}");
            Console.WriteLine($"  unparsed   : {result.Unparsed}");
            if (result.Partial || result.Unparsed)
                Console.WriteLine("  Canh bao: chi subscribe duoc mot phan / ket qua chua day du, kiem tra lai.");

            // --- Buoc 4: Bo subscribe (socket dong khi het khoi await using) ---
            await ws.UnsubscribeAllEventsAsync();

            // --- Response Summary ---
            Console.WriteLine("\n[Response] status|subscribed|partial|unparsed");
            Console.WriteLine($"{result.Status}|{result.Subscribed}|{result.Partial}|{result.Unparsed}");
        }
        // Khong in thong diep server/topic: topic chua so tai khoan
        catch (SsiException ex)
        {
            Console.WriteLine(ex switch
            {
                TradingWsError e => $"TradingWsError: status={e.Status} code={e.ErrorCode} (kiem tra scope trading WS).",
                WebSocketException => $"{ex.GetType().Name}: timeout cho ack hoac mat ket noi. Chua ro server da nhan chua, kiem tra lai truoc khi subscribe lai.",
                _ => $"{ex.GetType().Name}: code={ex.Code}",
            });
            Environment.ExitCode = 1;
        }
    }
}
