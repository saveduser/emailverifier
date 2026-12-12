const koffi = require('koffi');
const path = require('path');


const extenstion=process.platform === 'win32' ? 'dll' : process.platform === 'darwin' ? 'dylib' : 'so';
const libPath = path.join(__dirname, `libverifier.${extenstion}`);

const lib = koffi.load(libPath);


const Verify = lib.func('int Verify(const char *)');
const FreeResult = lib.func('void FreeResult(void *)');

// Free strings returned by Go with the library's own FreeResult instead of
// koffi.free(), so allocation and deallocation use the same runtime (important
// on Windows, where the CRTs can differ).
const GoString = koffi.disposable('GoString', 'str', (ptr) => FreeResult(ptr));
const VerifyBatch = lib.func('GoString VerifyBatch(const char *)');

function verifyEmail(email) {
  return Verify(email);
}
// 2. Batch verification
function verifyEmailsBatch(emails) {
  // Convert JS array to JSON string for Go
  const jsonInput = JSON.stringify(emails);

  // Call the Go native function. The returned string is copied to JS and the
  // native buffer is released automatically via the disposable type.
  const jsonResult = VerifyBatch(jsonInput);

  // Parse the result back to a JS array
  return JSON.parse(jsonResult);
}

module.exports = {
  verifyEmail,verifyEmailsBatch
};
