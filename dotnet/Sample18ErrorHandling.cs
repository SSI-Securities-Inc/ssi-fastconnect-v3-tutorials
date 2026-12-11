// Sample 18 — Bat loi SDK va doc RetryAfterMs khi goi API doc
// Bat dung loai loi cua SDK, doc RetryAfterMs khi bi rate limit. Chi goi API doc (market data).
//
// Luong:
//   1. Goi mot API doc hop le (master data)
//   2. Goi API doc voi tham so sai de thay loi bi SDK chan tai client
//   3. Bat loi theo thu tu: lop con truoc, lop cha sau
//   4. Chi in Message / Code / StatusCode, khong in Headers, body, config, token
//
// Luu y:
//   - SDK tu cho Retry-After va thu lai GET toi da 3 lan (<= 30 giay moi lan). RateLimitException
//     toi duoc code ban nghia la SDK da bo cuoc: doc RetryAfterMs, cho roi chay lai.
//   - Lenh dat/huy khong bao gio duoc SDK tu retry. DuplicateRequestException (409, con cua
//     ApiException): lenh goc co the dang nam tren san, tra so lenh, dung gui lai.
//   - ForbiddenException (403, con cua AuthenticationException, can SDK >= 3.4.2): token con han
//     nhung thieu scope, khong can OTP moi. Dat nhanh nay TRUOC AuthenticationException.

using SsiSdk;

public static class Sample18ErrorHandling
{
    public static async Task RunAsync()
    {
        var config = SampleConfig.Create();
        using var auth = new AuthClient(config);
        await AuthHelper.EnsureAuthAsync(auth);

        var data = new DataClient(auth);

        var masterCount = 0;
        var errorType = "none";
        try
        {
            // --- Buoc 1: Goi API doc hop le ---
            var master = await data.MarketData.GetMasterDataAsync();
            masterCount = master.Count;
            Console.WriteLine($"Master data: {masterCount} ma");

            // --- Buoc 2: language ngoai "vn"/"en" -> SDK tu choi tai client, chua gui request ---
            await data.MarketData.GetCorporateActionsAsync(language: "xx");
        }
        catch (SsiException ex)
        {
            // --- Buoc 3: Bat loi, lop con truoc lop cha (switch xet tu tren xuong) ---
            errorType = ex.GetType().Name;
            Console.WriteLine(ex switch
            {
                RateLimitException r => $"Rate limit (HTTP 429): doi {r.RetryAfterMs?.ToString() ?? "khong ro"} ms roi chay lai",
                ValidationException => $"ValidationException (chua gui request): {ex.Message}",
                ForbiddenException => $"403 thieu quyen/scope (code={ex.Code}): {ex.Message}; khong can OTP moi", // truoc AuthenticationException
                AuthenticationException => $"Loi xac thuc (code={ex.Code}): {ex.Message}",
                ApiException => $"Server tu choi: code={ex.Code} status={ex.StatusCode}: {ex.Message}",
                _ => $"{errorType}: {ex.Message}",
            });
        }

        // --- Response Summary ---
        Console.WriteLine("\n[Response] master_count|error_type");
        Console.WriteLine($"{masterCount}|{errorType}");
    }
}
