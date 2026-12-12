import verifier
import time
emails = [f"test{i}@gmail.com" for i in range(100000)]

start = time.perf_counter()

results = verifier.verify_email_batch(emails)  # Wait for completion

elapsed = time.perf_counter() - start

assert results is not None, "Verification did not return results"

print(f"Input count: {len(emails)}")
print(f"Result count: {len(results)}")
print(f"Valid: {sum(results)}")
print(f"Invalid: {len(results) - sum(results)}")
print(f"Time: {elapsed * 1000:.3f} ms")
print(f"Throughput: {len(emails) / elapsed:,.0f} emails/sec")