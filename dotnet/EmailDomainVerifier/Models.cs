using System.Text.Json.Serialization;

namespace EmailDomainVerifier;

public sealed class VerificationOptions
{
    [JsonPropertyName("workers")]
    public int? Workers { get; set; }

    [JsonPropertyName("timeoutMs")]
    public int? TimeoutMs { get; set; }

    [JsonPropertyName("maxRetries")]
    public int? MaxRetries { get; set; }

    [JsonPropertyName("retryDelayMs")]
    public int? RetryDelayMs { get; set; }

    [JsonPropertyName("batchTimeoutMs")]
    public int? BatchTimeoutMs { get; set; }

    [JsonPropertyName("checkDisposable")]
    public bool? CheckDisposable { get; set; }

    [JsonPropertyName("disposableDomains")]
    public IReadOnlyList<string>? DisposableDomains { get; set; }

    internal bool HasAnyValue() =>
        Workers.HasValue ||
        TimeoutMs.HasValue ||
        MaxRetries.HasValue ||
        RetryDelayMs.HasValue ||
        BatchTimeoutMs.HasValue ||
        CheckDisposable.HasValue ||
        (DisposableDomains is { Count: > 0 });
}

public sealed class VerificationResult
{
    [JsonPropertyName("email")]
    public string Email { get; set; } = string.Empty;

    [JsonPropertyName("isSyntaxValid")]
    public bool IsSyntaxValid { get; set; }

    [JsonPropertyName("domainExists")]
    public bool DomainExists { get; set; }

    [JsonPropertyName("hasMXRecords")]
    public bool HasMXRecords { get; set; }

    [JsonPropertyName("hasAddressRecords")]
    public bool? HasAddressRecords { get; set; }

    [JsonPropertyName("isValid")]
    public bool IsValid { get; set; }

    [JsonPropertyName("status")]
    public string Status { get; set; } = string.Empty;

    [JsonPropertyName("error")]
    public string? Error { get; set; }

    [JsonPropertyName("isDisposable")]
    public bool? IsDisposable { get; set; }
}

public sealed class VerificationSummary
{
    [JsonPropertyName("total")]
    public int Total { get; init; }

    [JsonPropertyName("valid")]
    public int Valid { get; init; }

    [JsonPropertyName("invalid")]
    public int Invalid { get; init; }

    [JsonPropertyName("inconclusive")]
    public int Inconclusive { get; init; }

    [JsonPropertyName("byStatus")]
    public Dictionary<string, int> ByStatus { get; init; } = new();
}
