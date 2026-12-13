const zlib = require("zlib");
const { performance } = require("perf_hooks");
const {
  verifyEmailsBatchDetailed,
  summarizeVerification,
} = require(".");

// Same dataset and workload construction as go/tests/throughput_test.go so the
// numbers are directly comparable across languages.
const DATASET_URL =
  "https://s3-us-west-1.amazonaws.com/umbrella-static/top-1m.csv.zip";

// Default: 10,000 emails across 100 unique domains (50 real + 50 .invalid).
// Override with:
//   node throughput_test.js 10000 100                (argv: [emails] [domains])
//   THROUGHPUT_EMAILS=10000 THROUGHPUT_DOMAINS=100   (env)
function parsePositiveInt(raw, fallback) {
  const value = Number(raw);
  return Number.isInteger(value) && value >= 1 ? value : fallback;
}

const EMAIL_COUNT = parsePositiveInt(
  process.argv[2] || process.env.THROUGHPUT_EMAILS || process.env.THROUGHPUT_LIMIT,
  10000
);
const UNIQUE_DOMAINS = parsePositiveInt(
  process.argv[3] || process.env.THROUGHPUT_DOMAINS,
  100
);

// Minimal ZIP reader for the single .csv entry in the Umbrella archive.
// Avoids adding a dependency just for this benchmark.
function extractCsv(buf) {
  // Locate the End Of Central Directory record (scan backwards; it is at most
  // 22 + 65535 bytes from the end).
  let eocd = -1;
  const min = Math.max(0, buf.length - 22 - 0xffff);
  for (let i = buf.length - 22; i >= min; i--) {
    if (buf.readUInt32LE(i) === 0x06054b50) {
      eocd = i;
      break;
    }
  }
  if (eocd < 0) throw new Error("zip: end of central directory not found");

  const entryCount = buf.readUInt16LE(eocd + 10);
  let p = buf.readUInt32LE(eocd + 16); // central directory offset

  for (let i = 0; i < entryCount; i++) {
    if (buf.readUInt32LE(p) !== 0x02014b50) {
      throw new Error("zip: bad central directory entry");
    }
    const method = buf.readUInt16LE(p + 10);
    const compressedSize = buf.readUInt32LE(p + 20);
    const nameLen = buf.readUInt16LE(p + 28);
    const extraLen = buf.readUInt16LE(p + 30);
    const commentLen = buf.readUInt16LE(p + 32);
    const localOffset = buf.readUInt32LE(p + 42);
    const name = buf.toString("utf8", p + 46, p + 46 + nameLen);

    if (name.endsWith(".csv")) {
      if (buf.readUInt32LE(localOffset) !== 0x04034b50) {
        throw new Error("zip: bad local file header");
      }
      const localNameLen = buf.readUInt16LE(localOffset + 26);
      const localExtraLen = buf.readUInt16LE(localOffset + 28);
      const dataStart = localOffset + 30 + localNameLen + localExtraLen;
      const raw = buf.subarray(dataStart, dataStart + compressedSize);

      if (method === 0) return raw;
      if (method === 8) return zlib.inflateRawSync(raw);
      throw new Error(`zip: unsupported compression method ${method}`);
    }

    p += 46 + nameLen + extraLen + commentLen;
  }

  throw new Error("zip: no .csv entry found");
}

async function fetchDomains(limit) {
  const response = await fetch(DATASET_URL);
  if (!response.ok) {
    throw new Error(`download failed: ${response.status} ${response.statusText}`);
  }

  const zip = Buffer.from(await response.arrayBuffer());
  const csv = extractCsv(zip).toString("utf8");

  const domains = [];
  const seen = new Set();
  for (const line of csv.split(/\r?\n/)) {
    if (!line) continue;
    const comma = line.indexOf(",");
    if (comma < 0) continue;

    const domain = line.slice(comma + 1).trim().toLowerCase();
    if (!domain || seen.has(domain)) continue;

    seen.add(domain);
    domains.push(domain);
    if (domains.length >= limit) break;
  }
  return domains;
}

async function main() {
  const realCount = UNIQUE_DOMAINS > 1 ? Math.max(1, Math.floor(UNIQUE_DOMAINS / 2)) : 1;
  const invalidCount = UNIQUE_DOMAINS - realCount;

  const realDomains = await fetchDomains(realCount);
  if (realDomains.length === 0) {
    throw new Error("no domains loaded");
  }

  const domainPool = [
    ...realDomains,
    ...Array.from({ length: invalidCount }, (_, i) => `nonexistent-${i}.invalid`),
  ];
  const emails = Array.from(
    { length: EMAIL_COUNT },
    (_, i) => `test${i}@${domainPool[i % domainPool.length]}`
  );

  console.log(
    `Loaded ${domainPool.length} unique domains (${realDomains.length} real, ${invalidCount} invalid); testing ${emails.length} emails`
  );

  const start = performance.now();
  const results = verifyEmailsBatchDetailed(emails);
  const elapsedMs = performance.now() - start;

  if (!Array.isArray(results)) {
    throw new Error("verification did not return results");
  }

  const summary = summarizeVerification(results);
  const { valid, invalid, inconclusive, byStatus } = summary;

  console.log(`Total emails: ${emails.length}`);
  console.log(`Valid: ${valid}`);
  console.log(`Invalid: ${invalid}`);
  console.log(`Inconclusive: ${inconclusive}`);
  console.log("Status breakdown:");
  for (const status of [
    "valid",
    "invalid_syntax",
    "domain_not_found",
    "no_mx",
    "dns_failure",
    "timeout",
    "cancelled",
  ]) {
    const count = byStatus[status] || 0;
    if (count) {
      console.log(`  ${status.padEnd(16)} ${count}`);
    }
  }

  const errorSamples = results.filter((result) => result.error);
  if (errorSamples.length > 0) {
    console.log("Error samples:");
    for (const result of errorSamples.slice(0, 3)) {
      console.log(`  ${result.email}: ${result.error}`);
    }
  }

  console.log(`Time taken: ${elapsedMs.toFixed(3)} ms`);
  console.log(
    `Throughput: ${(emails.length / (elapsedMs / 1000)).toFixed(2)} emails/sec`
  );
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
