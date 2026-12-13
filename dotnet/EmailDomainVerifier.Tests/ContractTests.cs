using System.Text.Json;
using System.Text.Json.Serialization;
using Xunit;

namespace EmailDomainVerifier.Tests;

public sealed class ContractTests
{
    private static readonly ContractVectors Vectors = LoadVectors();

    private static ContractVectors LoadVectors()
    {
        var dir = new DirectoryInfo(AppContext.BaseDirectory);
        while (dir is not null)
        {
            var candidate = Path.Combine(dir.FullName, "contract_tests", "vectors.json");
            if (File.Exists(candidate))
            {
                var raw = File.ReadAllText(candidate);
                return JsonSerializer.Deserialize<ContractVectors>(raw)
                    ?? throw new InvalidOperationException("Failed to deserialize contract vectors.");
            }
            dir = dir.Parent;
        }

        throw new FileNotFoundException("Could not locate contract_tests/vectors.json from test output directory.");
    }

    [Fact]
    public async Task SingleVerificationReturnsBooleanAndRawCode()
    {
        foreach (var invalid in Vectors.SingleInvalidSyntax)
        {
            Assert.False(EmailVerifier.VerifyEmail(invalid));
            Assert.Equal(0, EmailVerifier.VerifyEmailCode(invalid));
            Assert.False(await EmailVerifier.VerifyEmailAsync(invalid));
            Assert.Equal(0, await EmailVerifier.VerifyEmailCodeAsync(invalid));
        }
    }

    [Fact]
    public async Task EmptyBatchReturnsEmptyList()
    {
        Assert.Empty(EmailVerifier.VerifyEmailsBatch(Array.Empty<string>()));
        Assert.Empty(EmailVerifier.VerifyEmailsBatchDetailed(Array.Empty<string>()));
        Assert.Empty(await EmailVerifier.VerifyEmailsBatchAsync(Array.Empty<string>()));
        Assert.Empty(await EmailVerifier.VerifyEmailsBatchDetailedAsync(Array.Empty<string>()));
    }

    [Fact]
    public async Task InvalidSyntaxBatchPreservesOrderAndSchemaWithAndWithoutOptions()
    {
        var inputs = Vectors.InvalidSyntaxBatch;
        var disposableOpts = new VerificationOptions
        {
            Workers = Vectors.BatchOptions.Workers,
            TimeoutMs = Vectors.BatchOptions.TimeoutMs,
            MaxRetries = Vectors.BatchOptions.MaxRetries,
            RetryDelayMs = Vectors.BatchOptions.RetryDelayMs,
            BatchTimeoutMs = Vectors.BatchOptions.BatchTimeoutMs,
            CheckDisposable = true,
            DisposableDomains = new[] { "temp.example" },
        };

        foreach (var opts in new VerificationOptions?[] { null, Vectors.BatchOptions, disposableOpts })
        {
            var booleans = EmailVerifier.VerifyEmailsBatch(inputs, opts);
            Assert.Equal(inputs.Select(_ => false), booleans);

            var detailed = EmailVerifier.VerifyEmailsBatchDetailed(inputs, opts);
            Assert.Equal(inputs.Count, detailed.Count);

            for (var i = 0; i < inputs.Count; i++)
            {
                Assert.Equal(inputs[i], detailed[i].Email);
                Assert.False(detailed[i].IsSyntaxValid);
                Assert.False(detailed[i].DomainExists);
                Assert.False(detailed[i].HasMXRecords);
                Assert.False(detailed[i].IsValid);
                Assert.Equal("invalid_syntax", detailed[i].Status);
            }

            var asyncDetailed = await EmailVerifier.VerifyEmailsBatchDetailedAsync(inputs, opts);
            Assert.Equal(detailed.Select(d => d.Email), asyncDetailed.Select(d => d.Email));
            Assert.Equal(detailed.Select(d => d.Status), asyncDetailed.Select(d => d.Status));

            var summary = EmailVerifier.VerifyEmailsBatchSummary(inputs, opts);
            Assert.Equal(inputs.Count, summary.Total);
            Assert.Equal(0, summary.Valid);
            Assert.Equal(inputs.Count, summary.Invalid);
            Assert.Equal(0, summary.Inconclusive);
            Assert.Equal(inputs.Count, summary.ByStatus["invalid_syntax"]);

            var asyncSummary = await EmailVerifier.VerifyEmailsBatchSummaryAsync(inputs, opts);
            Assert.Equal(summary.Total, asyncSummary.Total);
            Assert.Equal(summary.ByStatus, asyncSummary.ByStatus);
        }
    }

    [Fact]
    public void SummarizeVerificationAggregatesAllStatusesConsistently()
    {
        var actual = EmailVerifier.SummarizeVerification(Vectors.SummarySample.Results);
        var expected = Vectors.SummarySample.ExpectedSummary;

        Assert.Equal(expected.Total, actual.Total);
        Assert.Equal(expected.Valid, actual.Valid);
        Assert.Equal(expected.Invalid, actual.Invalid);
        Assert.Equal(expected.Inconclusive, actual.Inconclusive);
        Assert.Equal(expected.ByStatus, actual.ByStatus);
    }

    [Fact]
    public void NullInputsThrowArgumentNullException()
    {
        Assert.Throws<ArgumentNullException>(() => EmailVerifier.VerifyEmail(null!));
        Assert.Throws<ArgumentNullException>(() => EmailVerifier.VerifyEmailsBatch(null!));
        Assert.Throws<ArgumentNullException>(() => EmailVerifier.SummarizeVerification(null!));
    }

    private sealed class ContractVectors
    {
        [JsonPropertyName("singleInvalidSyntax")]
        public List<string> SingleInvalidSyntax { get; init; } = new();

        [JsonPropertyName("invalidSyntaxBatch")]
        public List<string> InvalidSyntaxBatch { get; init; } = new();

        [JsonPropertyName("batchOptions")]
        public VerificationOptions BatchOptions { get; init; } = new();

        [JsonPropertyName("summarySample")]
        public SummarySampleDto SummarySample { get; init; } = new();
    }

    private sealed class SummarySampleDto
    {
        [JsonPropertyName("results")]
        public List<VerificationResult> Results { get; init; } = new();

        [JsonPropertyName("expectedSummary")]
        public VerificationSummary ExpectedSummary { get; init; } = new();
    }
}
