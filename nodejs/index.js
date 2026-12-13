const fs = require('fs');
const koffi = require('koffi');
const path = require('path');
const { promisify } = require('util');

function resolveLibraryPath() {
  const osName = process.platform === 'win32'
    ? 'windows'
    : process.platform === 'darwin'
      ? 'darwin'
      : 'linux';
  const ext = osName === 'windows' ? 'dll' : osName === 'darwin' ? 'dylib' : 'so';
  const archName = process.arch;

  const candidates = [
    path.join(__dirname, `libverifier-${osName}-${archName}.${ext}`),
    path.join(__dirname, 'bin', `libverifier-${osName}-${archName}.${ext}`),
    path.join(__dirname, `libverifier.${ext}`),
  ];

  const found = candidates.find((candidate) => fs.existsSync(candidate));
  if (!found) {
    throw new Error(
      `Native library not found for ${osName}-${archName}. Looked in:\n` +
      candidates.map((c) => `  - ${c}`).join('\n')
    );
  }
  return found;
}

const lib = koffi.load(resolveLibraryPath());

const Verify = lib.func('int Verify(const char *)');
const FreeCString = lib.func('void FreeCString(void *)');

// Free strings returned by Go with the library's own FreeCString instead of
// koffi.free(), so allocation and deallocation use the same runtime (important
// on Windows, where the CRTs can differ).
const GoString = koffi.disposable('GoString', 'str', (ptr) => FreeCString(ptr));
const VerifyBatch = lib.func('GoString VerifyBatch(const char *)');

let VerifyBatchWithOptions = null;
try {
  VerifyBatchWithOptions = lib.func('GoString VerifyBatchWithOptions(const char *, const char *)');
} catch {
  // Older native builds only export VerifyBatch.
}

const verifyAsync = promisify(Verify.async);
const verifyBatchAsync = promisify(VerifyBatch.async);
const verifyBatchWithOptionsAsync = VerifyBatchWithOptions
  ? promisify(VerifyBatchWithOptions.async)
  : null;

function normalizeBatchOptions(options) {
  if (options == null) {
    return null;
  }
  if (typeof options !== 'object' || Array.isArray(options)) {
    throw new TypeError('options must be an object');
  }
  const normalized = {};
  const keys = [
    'workers',
    'timeoutMs',
    'maxRetries',
    'retryDelayMs',
    'batchTimeoutMs',
    'checkDisposable',
    'disposableDomains',
  ];
  for (const key of keys) {
    if (options[key] !== undefined && options[key] !== null) {
      normalized[key] = options[key];
    }
  }
  return Object.keys(normalized).length > 0 ? normalized : null;
}

function invokeVerifyBatch(payload, normalizedOptions) {
  if (normalizedOptions === null) {
    return VerifyBatch(payload);
  }
  if (!VerifyBatchWithOptions) {
    throw new Error('Loaded native library does not export VerifyBatchWithOptions; rebuild libverifier to pass options');
  }
  return VerifyBatchWithOptions(payload, JSON.stringify(normalizedOptions));
}

function invokeVerifyBatchAsync(payload, normalizedOptions) {
  if (normalizedOptions === null) {
    return verifyBatchAsync(payload);
  }
  if (!verifyBatchWithOptionsAsync) {
    return Promise.reject(
      new Error('Loaded native library does not export VerifyBatchWithOptions; rebuild libverifier to pass options')
    );
  }
  return verifyBatchWithOptionsAsync(payload, JSON.stringify(normalizedOptions));
}

// 1. Single verification (returns boolean; inconclusive -1 maps to false)
function verifyEmail(email) {
  return Verify(email) === 1;
}

// Raw single verification code: 1 = valid, 0 = definitive failure, -1 = inconclusive
function verifyEmailCode(email) {
  return Verify(email);
}

async function verifyEmailAsync(email) {
  return (await verifyAsync(email)) === 1;
}

function verifyEmailCodeAsync(email) {
  return verifyAsync(email);
}

function _verifyEmailsBatchDetailed(emails, options) {
  const payload = JSON.stringify(emails);
  const normalizedOptions = normalizeBatchOptions(options);
  const jsonResult = invokeVerifyBatch(payload, normalizedOptions);
  return JSON.parse(jsonResult);
}

async function _verifyEmailsBatchDetailedAsync(emails, options) {
  const payload = JSON.stringify(emails);
  const normalizedOptions = normalizeBatchOptions(options);
  const jsonResult = await invokeVerifyBatchAsync(payload, normalizedOptions);
  return JSON.parse(jsonResult);
}

// 2. Batch verification (backward-compatible booleans)
function verifyEmailsBatch(emails, options) {
  // Inconclusive results (dns_failure, timeout, cancelled) map to false. Use
  // verifyEmailsBatchDetailed() to tell them apart from real invalid results.
  return _verifyEmailsBatchDetailed(emails, options).map((result) => Boolean(result.isValid));
}

async function verifyEmailsBatchAsync(emails, options) {
  const results = await _verifyEmailsBatchDetailedAsync(emails, options);
  return results.map((result) => Boolean(result.isValid));
}

// Structured batch verification: each result includes `status` and, for
// inconclusive outcomes, an `error` with the underlying DNS message.
function verifyEmailsBatchDetailed(emails, options) {
  return _verifyEmailsBatchDetailed(emails, options);
}

function verifyEmailsBatchDetailedAsync(emails, options) {
  return _verifyEmailsBatchDetailedAsync(emails, options);
}

// Statuses that mean "we could not decide", as opposed to "definitely invalid".
const INCONCLUSIVE_STATUSES = new Set(['dns_failure', 'timeout', 'cancelled']);

function summarizeVerification(results) {
  const byStatus = {};
  for (const result of results) {
    const status = result.status || '';
    byStatus[status] = (byStatus[status] || 0) + 1;
  }

  const valid = results.filter((result) => result.isValid).length;
  let inconclusive = 0;
  for (const status of INCONCLUSIVE_STATUSES) {
    inconclusive += byStatus[status] || 0;
  }

  return {
    total: results.length,
    valid,
    invalid: results.length - valid,
    inconclusive,
    byStatus,
  };
}

function verifyEmailsBatchSummary(emails, options) {
  return summarizeVerification(_verifyEmailsBatchDetailed(emails, options));
}

async function verifyEmailsBatchSummaryAsync(emails, options) {
  return summarizeVerification(await _verifyEmailsBatchDetailedAsync(emails, options));
}

module.exports = {
  verifyEmail,
  verifyEmailCode,
  verifyEmailAsync,
  verifyEmailCodeAsync,
  verifyEmailsBatch,
  verifyEmailsBatchAsync,
  verifyEmailsBatchDetailed,
  verifyEmailsBatchDetailedAsync,
  verifyEmailsBatchSummary,
  verifyEmailsBatchSummaryAsync,
  summarizeVerification,
  INCONCLUSIVE_STATUSES: [...INCONCLUSIVE_STATUSES],
};
