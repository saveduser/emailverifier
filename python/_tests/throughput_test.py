"""Throughput benchmark mirroring go/tests/throughput_test.go.

Uses the Cisco Umbrella top-1m CSV so the workload (real domains + invalid
domains) is the same as the Go benchmark and the numbers are comparable.

Run from anywhere:
    python3 python/_tests/throughput_test.py [email_count] [unique_domains]

Defaults to 10,000 emails across 100 unique domains (50 real + 50 .invalid).
Override with arguments or THROUGHPUT_EMAILS / THROUGHPUT_DOMAINS env vars.
"""

import csv
import io
import os
import sys
import time
import urllib.request
import zipfile

# Make the `verifier` package importable regardless of the current directory.
sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

import verifier  # noqa: E402

DATASET_URL = "https://s3-us-west-1.amazonaws.com/umbrella-static/top-1m.csv.zip"


def fetch_domains(limit):
    with urllib.request.urlopen(DATASET_URL) as response:
        payload = response.read()

    with zipfile.ZipFile(io.BytesIO(payload)) as archive:
        name = next(
            (entry for entry in archive.namelist() if entry.endswith(".csv")),
            None,
        )
        if name is None:
            raise RuntimeError("zip: no .csv entry found")

        domains = []
        seen = set()
        with archive.open(name) as handle:
            text = io.TextIOWrapper(handle, encoding="utf-8", newline="")
            for record in csv.reader(text):
                if len(record) < 2:
                    continue
                domain = record[1].strip().lower()
                if not domain or domain in seen:
                    continue
                seen.add(domain)
                domains.append(domain)
                if len(domains) >= limit:
                    break

    return domains


def parse_positive_int(raw, fallback):
    try:
        val = int(raw)
        return val if val >= 1 else fallback
    except (TypeError, ValueError):
        return fallback


def main():
    email_count = parse_positive_int(
        sys.argv[1]
        if len(sys.argv) > 1
        else (os.environ.get("THROUGHPUT_EMAILS") or os.environ.get("THROUGHPUT_LIMIT")),
        10000,
    )
    unique_domains = parse_positive_int(
        sys.argv[2] if len(sys.argv) > 2 else os.environ.get("THROUGHPUT_DOMAINS"),
        100,
    )

    real_count = max(1, unique_domains // 2) if unique_domains > 1 else 1
    invalid_count = unique_domains - real_count

    real_domains = fetch_domains(real_count)
    if not real_domains:
        raise SystemExit("no domains loaded")

    domain_pool = real_domains + [
        f"nonexistent-{i}.invalid" for i in range(invalid_count)
    ]
    emails = [
        f"test{i}@{domain_pool[i % len(domain_pool)]}" for i in range(email_count)
    ]

    print(
        f"Loaded {len(domain_pool)} unique domains "
        f"({len(real_domains)} real, {invalid_count} invalid); "
        f"testing {len(emails)} emails"
    )

    start = time.perf_counter()
    results = verifier.verify_email_batch_detailed(emails)
    elapsed = time.perf_counter() - start

    if results is None:
        raise SystemExit("verification did not return results")

    summary = verifier.summarize_verification(results)
    valid = summary["valid"]
    invalid = summary["invalid"]

    print(f"Total emails: {len(emails)}")
    print(f"Valid: {valid}")
    print(f"Invalid: {invalid}")
    print(f"Inconclusive: {summary['inconclusive']}")
    print("Status breakdown:")
    for status in (
        "valid",
        "invalid_syntax",
        "domain_not_found",
        "no_mx",
        "dns_failure",
        "timeout",
        "cancelled",
    ):
        count = summary["byStatus"].get(status, 0)
        if count:
            print(f"  {status:<16} {count}")

    error_samples = [result for result in results if result.get("error")]
    if error_samples:
        print("Error samples:")
        for result in error_samples[:3]:
            print(f"  {result['email']}: {result['error']}")

    print(f"Time taken: {elapsed * 1000:.3f} ms")
    print(f"Throughput: {len(emails) / elapsed:,.2f} emails/sec")


if __name__ == "__main__":
    main()
