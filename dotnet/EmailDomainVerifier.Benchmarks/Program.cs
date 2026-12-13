using System.Diagnostics;
using System.IO.Compression;
using EmailDomainVerifier;

const string DatasetUrl = "https://s3-us-west-1.amazonaws.com/umbrella-static/top-1m.csv.zip";

static int ParsePositiveInt(string? raw, int fallback) =>
    int.TryParse(raw, out var val) && val >= 1 ? val : fallback;

static async Task<List<string>> FetchDomainsAsync(int limit)
{
    using var http = new HttpClient();
    await using var stream = await http.GetStreamAsync(DatasetUrl);
    using var archive = new ZipArchive(stream, ZipArchiveMode.Read);

    var entry = archive.Entries.FirstOrDefault(e => e.Name.EndsWith(".csv", StringComparison.OrdinalIgnoreCase))
        ?? throw new InvalidOperationException("zip: no .csv entry found");

    var domains = new List<string>(limit);
    var seen = new HashSet<string>(StringComparer.Ordinal);

    using var reader = new StreamReader(entry.Open());
    while (await reader.ReadLineAsync() is { } line)
    {
        if (string.IsNullOrWhiteSpace(line)) continue;
        var comma = line.IndexOf(',');
        if (comma < 0) continue;

        var domain = line[(comma + 1)..].Trim().ToLowerInvariant();
        if (domain.Length == 0 || !seen.Add(domain)) continue;

        domains.Add(domain);
        if (domains.Count >= limit) break;
    }

    return domains;
}

var emailCount = ParsePositiveInt(
    args.ElementAtOrDefault(0) ?? Environment.GetEnvironmentVariable("THROUGHPUT_EMAILS") ?? Environment.GetEnvironmentVariable("THROUGHPUT_LIMIT"),
    10_000);
var uniqueDomains = ParsePositiveInt(
    args.ElementAtOrDefault(1) ?? Environment.GetEnvironmentVariable("THROUGHPUT_DOMAINS"),
    100);

var realCount = uniqueDomains > 1 ? Math.Max(1, uniqueDomains / 2) : 1;
var invalidCount = uniqueDomains - realCount;

var realDomains = await FetchDomainsAsync(realCount);
if (realDomains.Count == 0)
{
    Console.Error.WriteLine("no domains loaded");
    return 1;
}

var domainPool = new List<string>(realDomains.Count + invalidCount);
domainPool.AddRange(realDomains);
for (var i = 0; i < invalidCount; i++)
{
    domainPool.Add($"nonexistent-{i}.invalid");
}

var emails = new string[emailCount];
for (var i = 0; i < emailCount; i++)
{
    emails[i] = $"test{i}@{domainPool[i % domainPool.Count]}";
}

Console.WriteLine($"Loaded {domainPool.Count} unique domains ({realDomains.Count} real, {invalidCount} invalid); testing {emails.Length} emails");

var sw = Stopwatch.StartNew();
var results = EmailVerifier.VerifyEmailsBatchDetailed(emails);
sw.Stop();

var elapsedMs = sw.Elapsed.TotalMilliseconds;
var summary = EmailVerifier.SummarizeVerification(results);

Console.WriteLine($"Total emails: {emails.Length}");
Console.WriteLine($"Valid: {summary.Valid}");
Console.WriteLine($"Invalid: {summary.Invalid}");
Console.WriteLine($"Inconclusive: {summary.Inconclusive}");
Console.WriteLine("Status breakdown:");
foreach (var status in new[] { "valid", "invalid_syntax", "domain_not_found", "no_mx", "dns_failure", "timeout", "cancelled" })
{
    if (summary.ByStatus.TryGetValue(status, out var count) && count > 0)
    {
        Console.WriteLine($"  {status,-16} {count}");
    }
}

var errorSamples = results.Where(r => !string.IsNullOrEmpty(r.Error)).Take(3).ToList();
if (errorSamples.Count > 0)
{
    Console.WriteLine("Error samples:");
    foreach (var sample in errorSamples)
    {
        Console.WriteLine($"  {sample.Email}: {sample.Error}");
    }
}

Console.WriteLine($"Time taken: {elapsedMs:F3} ms");
Console.WriteLine($"Throughput: {emails.Length / (elapsedMs / 1000.0):N2} emails/sec");
return 0;
