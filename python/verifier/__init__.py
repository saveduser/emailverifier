
import ctypes
import json
import os
import platform


_dir = os.path.dirname(__file__)
_system = platform.system()

if _system == 'Windows':
    _lib_name = "libverifier.dll"
elif _system == 'Darwin':
    _lib_name = "libverifier.dylib"
else:
    _lib_name = "libverifier.so"

_lib_path = os.path.join(_dir, _lib_name)

# Load the library.
_lib = ctypes.CDLL(_lib_path)

# Verify returns 1 for valid, 0 for a definitive failure, and -1 when the
# result is inconclusive (DNS/network/timeout/context error).
_lib.Verify.argtypes = [ctypes.c_char_p]
_lib.Verify.restype = ctypes.c_int

# VerifyBatch takes a JSON array and returns a JSON array of structured results.
_lib.VerifyBatch.argtypes = [ctypes.c_char_p]
_lib.VerifyBatch.restype = ctypes.c_void_p

# Free strings returned by VerifyBatch. FreeCString is the current name;
# FreeResult is kept as a fallback for older builds.
_free = getattr(_lib, "FreeCString", None) or getattr(_lib, "FreeResult", None)
if _free is not None:
    _free.argtypes = [ctypes.c_void_p]
    _free.restype = None


def verify_email(email: str) -> bool:
    """Return True only when domain-level verification passed."""
    return _lib.Verify(email.encode("utf-8")) == 1


def _verify_email_batch_detailed(emails: list[str]) -> list[dict]:
    payload = json.dumps(emails).encode("utf-8")
    result_ptr = _lib.VerifyBatch(payload)

    if not result_ptr:
        raise RuntimeError("VerifyBatch returned a null pointer")

    try:
        raw = ctypes.cast(result_ptr, ctypes.c_char_p).value
        return json.loads(raw.decode("utf-8"))
    finally:
        # Release the C string allocated by the native library.
        if _free is not None:
            _free(result_ptr)


def verify_email_batch(emails: list[str]) -> list[bool]:
    """Return domain-level validity for each address, preserving input order."""
    return [bool(result.get("isValid")) for result in _verify_email_batch_detailed(emails)]


def verify_email_batch_detailed(emails: list[str]) -> list[dict]:
    """Return structured verification results for each address."""
    return _verify_email_batch_detailed(emails)
