using System.Runtime.InteropServices;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace EmailDomainVerifier;

public static class EmailVerifier
{
    public static readonly IReadOnlySet<string> InconclusiveStatuses = new HashSet<string>(StringComparer.Ordinal)
    {
        "dns_failure",
        "timeout",
        "cancelled",
    };

    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull,
    };

    public static bool VerifyEmail(string email)
    {
        ArgumentNullException.ThrowIfNull(email);
        return NativeMethods.Verify(email) == 1;
    }

    public static int VerifyEmailCode(string email)
    {
        ArgumentNullException.ThrowIfNull(email);
        return NativeMethods.Verify(email);
    }

    public static Task<bool> VerifyEmailAsync(string email, CancellationToken cancellationToken = default) =>
        Task.Run(() => VerifyEmail(email), cancellationToken);

    public static Task<int> VerifyEmailCodeAsync(string email, CancellationToken cancellationToken = default) =>
        Task.Run(() => VerifyEmailCode(email), cancellationToken);

    public static IReadOnlyList<bool> VerifyEmailsBatch(
        IEnumerable<string> emails,
        VerificationOptions? options = null)
    {
        var detailed = VerifyEmailsBatchDetailed(emails, options);
        var flags = new bool[detailed.Count];
        for (var i = 0; i < detailed.Count; i++)
        {
            flags[i] = detailed[i].IsValid;
        }
        return flags;
    }

    public static Task<IReadOnlyList<bool>> VerifyEmailsBatchAsync(
        IEnumerable<string> emails,
        VerificationOptions? options = null,
        CancellationToken cancellationToken = default) =>
        Task.Run(() => VerifyEmailsBatch(emails, options), cancellationToken);

    public static IReadOnlyList<VerificationResult> VerifyEmailsBatchDetailed(
        IEnumerable<string> emails,
        VerificationOptions? options = null)
    {
        ArgumentNullException.ThrowIfNull(emails);

        var emailList = emails as IReadOnlyCollection<string> ?? emails.ToList();
        var payload = JsonSerializer.Serialize(emailList, JsonOptions);

        IntPtr ptr;
        if (options is not null && options.HasAnyValue())
        {
            var optionsPayload = JsonSerializer.Serialize(options, JsonOptions);
            try
            {
                ptr = NativeMethods.VerifyBatchWithOptions(payload, optionsPayload);
            }
            catch (EntryPointNotFoundException ex)
            {
                throw new NotSupportedException(
                    "Loaded native library does not export VerifyBatchWithOptions; rebuild libverifier to pass options.",
                    ex);
            }
        }
        else
        {
            ptr = NativeMethods.VerifyBatch(payload);
        }

        if (ptr == IntPtr.Zero)
        {
            throw new InvalidOperationException("VerifyBatch returned a null pointer.");
        }

        try
        {
            var json = Marshal.PtrToStringUTF8(ptr) ?? "[]";
            return JsonSerializer.Deserialize<List<VerificationResult>>(json, JsonOptions)
                ?? new List<VerificationResult>();
        }
        finally
        {
            NativeMethods.FreeCString(ptr);
        }
    }

    public static Task<IReadOnlyList<VerificationResult>> VerifyEmailsBatchDetailedAsync(
        IEnumerable<string> emails,
        VerificationOptions? options = null,
        CancellationToken cancellationToken = default) =>
        Task.Run(() => VerifyEmailsBatchDetailed(emails, options), cancellationToken);

    public static VerificationSummary VerifyEmailsBatchSummary(
        IEnumerable<string> emails,
        VerificationOptions? options = null) =>
        SummarizeVerification(VerifyEmailsBatchDetailed(emails, options));

    public static Task<VerificationSummary> VerifyEmailsBatchSummaryAsync(
        IEnumerable<string> emails,
        VerificationOptions? options = null,
        CancellationToken cancellationToken = default) =>
        Task.Run(() => VerifyEmailsBatchSummary(emails, options), cancellationToken);

    public static VerificationSummary SummarizeVerification(IEnumerable<VerificationResult> results)
    {
        ArgumentNullException.ThrowIfNull(results);

        var byStatus = new Dictionary<string, int>(StringComparer.Ordinal);
        var total = 0;
        var valid = 0;

        foreach (var result in results)
        {
            total++;
            var status = result.Status ?? string.Empty;
            byStatus[status] = byStatus.GetValueOrDefault(status) + 1;
            if (result.IsValid)
            {
                valid++;
            }
        }

        var inconclusive = 0;
        foreach (var status in InconclusiveStatuses)
        {
            inconclusive += byStatus.GetValueOrDefault(status);
        }

        return new VerificationSummary
        {
            Total = total,
            Valid = valid,
            Invalid = total - valid,
            Inconclusive = inconclusive,
            ByStatus = byStatus,
        };
    }
}
