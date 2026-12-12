const koffi = require('koffi');
const path = require('path');


const extenstion=process.platform === 'win32' ? 'dll' : process.platform === 'darwin' ? 'dylib' : 'so';
const libPath = path.join(__dirname, `libverifier.${extenstion}`);

const lib = koffi.load(libPath);


const Verify = lib.func('int Verify(const char *)');
const FreeCString = lib.func('void FreeCString(void *)');

// Free strings returned by Go with the library's own FreeCString instead of
// koffi.free(), so allocation and deallocation use the same runtime (important
// on Windows, where the CRTs can differ).
const GoString = koffi.disposable('GoString', 'str', (ptr) => FreeCString(ptr));
const VerifyBatch = lib.func('GoString VerifyBatch(const char *)');

function verifyEmail(email) {
  return Verify(email);
}

function _verifyEmailsBatchDetailed(emails) {
  // The native library accepts a JSON array and returns structured JSON.
  const jsonResult = VerifyBatch(JSON.stringify(emails));
  return JSON.parse(jsonResult);
}

// 2. Batch verification (backward-compatible booleans)
function verifyEmailsBatch(emails) {
  return _verifyEmailsBatchDetailed(emails).map((result) => result.isValid);
}

// Structured batch verification
function verifyEmailsBatchDetailed(emails) {
  return _verifyEmailsBatchDetailed(emails);
}

module.exports = {
  verifyEmail,verifyEmailsBatch,verifyEmailsBatchDetailed
};
