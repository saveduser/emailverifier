import ctypes
import json
import os
import platform
from typing import Any


def _resolve_library_path() -> str:
    base_dir = os.path.dirname(__file__)
    system = platform.system()
    if system == "Windows":
        os_name, ext = "windows", "dll"
    elif system == "Darwin":
        os_name, ext = "darwin", "dylib"
    else:
        os_name, ext = "linux", "so"

    machine = platform.machine().lower()
    arch_map = {
        "x86_64": "x64",
        "amd64": "x64",
        "arm64": "arm64",
        "aarch64": "arm64",
    }
    arch_name = arch_map.get(machine, machine)

    candidates = [
        os.path.join(base_dir, f"libverifier-{os_name}-{arch_name}.{ext}"),
        os.path.join(base_dir, "bin", f"libverifier-{os_name}-{arch_name}.{ext}"),
        os.path.join(base_dir, f"libverifier.{ext}"),
    ]
    for candidate in candidates:
        if os.path.exists(candidate):
            return candidate

    searched = "\n".join(f"  - {c}" for c in candidates)
    raise FileNotFoundError(
        f"Native library not found for {os_name}-{arch_name}. Looked in:\n{searched}"
    )


_lib = ctypes.CDLL(_resolve_library_path())

# Verify returns 1 for valid, 0 for a definitive failure, and -1 when the
# result is inconclusive (DNS/network/timeout/context error).
_lib.Verify.argtypes = [ctypes.c_char_p]
_lib.Verify.restype = ctypes.c_int

# VerifyBatch takes a JSON array and returns a JSON array of structured results.
_lib.VerifyBatch.argtypes = [ctypes.c_char_p]
_lib.VerifyBatch.restype = ctypes.c_void_p

_verify_batch_with_options = getattr(_lib, "VerifyBatchWithOptions", None)
if _verify_batch_with_options is not None:
    _verify_batch_with_options.argtypes = [ctypes.c_char_p, ctypes.c_char_p]
    _verify_batch_with_options.restype = ctypes.c_void_p

# Free strings returned by VerifyBatch. FreeCString is the current name;
# FreeResult is kept as a fallback for older builds.
_free = getattr(_lib, "FreeCString", None) or getattr(_lib, "FreeResult", None)
if _free is not None:
    _free.argtypes = [ctypes.c_void_p]
    _free.restype = None

_OPTION_KEY_MAP = {
    "workers": "workers",
    "timeoutMs": "timeoutMs",
    "timeout_ms": "timeoutMs",
    "maxRetries": "maxRetries",
    "max_retries": "maxRetries",
    "retryDelayMs": "retryDelayMs",
    "retry_delay_ms": "retryDelayMs",
    "batchTimeoutMs": "batchTimeoutMs",
    "batch_timeout_ms": "batchTimeoutMs",
    "checkDisposable": "checkDisposable",
    "check_disposable": "checkDisposable",
    "disposableDomains": "disposableDomains",
    "disposable_domains": "disposableDomains",
}


def _normalize_batch_options(options: dict[str, Any] | None) -> dict[str, Any] | None:
    if options is None:
        return None
    if not isinstance(options, dict):
        raise TypeError("options must be a dict or None")

    normalized: dict[str, Any] = {}
    for key, value in options.items():
        if value is None:
            continue
        mapped = _OPTION_KEY_MAP.get(key)
        if mapped is not None:
            normalized[mapped] = value

    return normalized or None


def verify_email(email: str) -> bool:
    """Return True only when domain-level verification passed."""
    return _lib.Verify(email.encode("utf-8")) == 1


def verify_email_code(email: str) -> int:
    """Return raw native status code: 1 valid, 0 definitive invalid, -1 inconclusive."""
    return int(_lib.Verify(email.encode("utf-8")))


def _verify_email_batch_detailed(
    emails: list[str], options: dict[str, Any] | None = None
) -> list[dict[str, Any]]:
    payload = json.dumps(emails).encode("utf-8")
    normalized_options = _normalize_batch_options(options)

    if normalized_options is None:
        result_ptr = _lib.VerifyBatch(payload)
    else:
        if _verify_batch_with_options is None:
            raise RuntimeError(
                "Loaded native library does not export VerifyBatchWithOptions; "
                "rebuild libverifier to pass options"
            )
        options_payload = json.dumps(normalized_options).encode("utf-8")
        result_ptr = _verify_batch_with_options(payload, options_payload)

    if not result_ptr:
        raise RuntimeError("VerifyBatch returned a null pointer")

    try:
        raw = ctypes.cast(result_ptr, ctypes.c_char_p).value
        return json.loads(raw.decode("utf-8"))
    finally:
        # Release the C string allocated by the native library.
        if _free is not None:
            _free(result_ptr)


def verify_email_batch(
    emails: list[str], options: dict[str, Any] | None = None
) -> list[bool]:
    """Return domain-level validity for each address, preserving input order.

    Inconclusive results (dns_failure, timeout, cancelled) map to False. Use
    verify_email_batch_detailed() when you need to tell them apart from a real
    invalid result.
    """
    return [
        bool(result.get("isValid"))
        for result in _verify_email_batch_detailed(emails, options)
    ]


def verify_email_batch_detailed(
    emails: list[str], options: dict[str, Any] | None = None
) -> list[dict[str, Any]]:
    """Return structured verification results for each address.

    Each result includes ``status`` (see the status table) and, for
    inconclusive outcomes, a human-readable ``error`` with the underlying DNS
    message.
    """
    return _verify_email_batch_detailed(emails, options)


# Statuses that mean "we could not decide", as opposed to "definitely invalid".
INCONCLUSIVE_STATUSES = frozenset({"dns_failure", "timeout", "cancelled"})


def summarize_verification(results: list[dict[str, Any]]) -> dict[str, Any]:
    """Aggregate detailed results into totals and a status histogram."""
    by_status: dict[str, int] = {}
    for result in results:
        status = result.get("status", "")
        by_status[status] = by_status.get(status, 0) + 1

    valid = sum(1 for result in results if result.get("isValid"))
    inconclusive = sum(by_status.get(status, 0) for status in INCONCLUSIVE_STATUSES)

    return {
        "total": len(results),
        "valid": valid,
        "invalid": len(results) - valid,
        "inconclusive": inconclusive,
        "byStatus": by_status,
    }


def verify_email_batch_summary(
    emails: list[str], options: dict[str, Any] | None = None
) -> dict[str, Any]:
    """Verify a batch and return totals plus a status histogram."""
    return summarize_verification(verify_email_batch_detailed(emails, options))


__all__ = [
    "INCONCLUSIVE_STATUSES",
    "summarize_verification",
    "verify_email",
    "verify_email_code",
    "verify_email_batch",
    "verify_email_batch_detailed",
    "verify_email_batch_summary",
]
