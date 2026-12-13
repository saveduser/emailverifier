"""Public alias package for email-domain-verifier.

Allows callers to ``import email_domain_verifier`` in addition to
``import verifier``.
"""

from verifier import (
    INCONCLUSIVE_STATUSES,
    summarize_verification,
    verify_email,
    verify_email_batch,
    verify_email_batch_detailed,
    verify_email_batch_summary,
    verify_email_code,
)

__all__ = [
    "INCONCLUSIVE_STATUSES",
    "summarize_verification",
    "verify_email",
    "verify_email_code",
    "verify_email_batch",
    "verify_email_batch_detailed",
    "verify_email_batch_summary",
]
