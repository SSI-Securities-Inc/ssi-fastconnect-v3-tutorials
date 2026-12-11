// Sample 23 — Topic filter dang danh sach ma (Topic.Build / Topic.BuildMany)
// Tu SDK 3.4.2, bo loc "a-b-c" la DANH SACH ma noi bang "-" (khong phai khoang theo chu cai).
// Build dung 1 topic, BuildMany dung moi ma 1 topic. Ham thuan: khong can mang, khong can config.
// Quy tac: toi da 100 ma khac nhau moi topic, moi ma 1-64 ky tu chu/so/_, ma duoc viet hoa, dau phay bi tu choi.
//
// Luong:
//   1. Topic.Build voi danh sach ma noi bang "-" (ma chu thuong duoc viet hoa)
//   2. Topic.BuildMany: moi ma mot topic
//   3. Ro chi so voi interval "*" (Topic.StreamIntervalAll)
//   4. Du lieu sai bi chan truoc khi gui (ValidationException)

using SsiSdk;

public static class Sample23TopicFilterList
{
    public static Task RunAsync()
    {
        // --- Buoc 1: Mot topic cho danh sach ma ---
        var list = Topic.Build("trade", "SSI-VND-HPG", "tick");
        Console.WriteLine(list);                                        // trade.SSI-VND-HPG@tick
        Console.WriteLine(Topic.Build("trade", "ssi-vnd-hpg", "tick")); // trade.SSI-VND-HPG@tick (viet hoa)

        // --- Buoc 2: Moi ma mot topic ---
        var topics = Topic.BuildMany("quote", ["SSI", "VND", "HPG"]);
        foreach (var t in topics) Console.WriteLine(t);              // quote.SSI, quote.VND, quote.HPG

        // --- Buoc 3: Ro chi so ---
        Console.WriteLine(Topic.Build("trade", "VN30", Topic.StreamIntervalAll)); // trade.VN30@*

        // --- Buoc 4: Du lieu sai bi chan truoc khi gui ---
        try { Topic.Build("trade", "SSI,VND", "tick"); }             // dau phay khong hop le
        catch (ValidationException ex) { Console.WriteLine($"{ex.GetType().Name}: {ex.Message}"); }

        // --- Response Summary ---
        Console.WriteLine("\n[Response] topic|topics_count");
        Console.WriteLine($"{list}|{topics.Count}");
        return Task.CompletedTask;
    }
}
