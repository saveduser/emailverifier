import json
import os
import sys
import unittest

ROOT_DIR = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
sys.path.insert(0, os.path.join(ROOT_DIR, "python"))

import email_domain_verifier  # noqa: E402
import verifier  # noqa: E402

with open(os.path.join(ROOT_DIR, "contract_tests", "vectors.json"), encoding="utf-8") as fh:
    VECTORS = json.load(fh)


class ContractTest(unittest.TestCase):
    def test_single_verification_bool_and_code(self):
        for invalid in VECTORS["singleInvalidSyntax"]:
            valid = verifier.verify_email(invalid)
            self.assertIsInstance(valid, bool)
            self.assertFalse(valid)
            self.assertEqual(verifier.verify_email_code(invalid), 0)

    def test_empty_batch(self):
        self.assertEqual(verifier.verify_email_batch([]), [])
        self.assertEqual(verifier.verify_email_batch_detailed([]), [])

    def test_invalid_syntax_batch_and_options(self):
        inputs = VECTORS["invalidSyntaxBatch"]
        snake_options = {
            "workers": 2,
            "timeout_ms": 500,
            "max_retries": 0,
            "retry_delay_ms": 10,
            "batch_timeout_ms": 5000,
        }

        for opts in (None, VECTORS["batchOptions"], snake_options):
            booleans = verifier.verify_email_batch(inputs, opts)
            self.assertEqual(booleans, [False] * len(inputs))

            detailed = verifier.verify_email_batch_detailed(inputs, opts)
            self.assertEqual(len(detailed), len(inputs))
            for idx, item in enumerate(detailed):
                self.assertEqual(item["email"], inputs[idx])
                self.assertFalse(item["isSyntaxValid"])
                self.assertFalse(item["domainExists"])
                self.assertFalse(item["hasMXRecords"])
                self.assertFalse(item["isValid"])
                self.assertEqual(item["status"], "invalid_syntax")

            summary = verifier.verify_email_batch_summary(inputs, opts)
            self.assertEqual(
                summary,
                {
                    "total": len(inputs),
                    "valid": 0,
                    "invalid": len(inputs),
                    "inconclusive": 0,
                    "byStatus": {"invalid_syntax": len(inputs)},
                },
            )

    def test_summarize_verification(self):
        summary = verifier.summarize_verification(VECTORS["summarySample"]["results"])
        self.assertEqual(summary, VECTORS["summarySample"]["expectedSummary"])

    def test_invalid_options_type_raises(self):
        with self.assertRaises(TypeError):
            verifier.verify_email_batch(["bad"], "not-a-dict")

    def test_email_domain_verifier_alias_exports(self):
        self.assertIs(email_domain_verifier.verify_email, verifier.verify_email)
        self.assertIs(
            email_domain_verifier.verify_email_batch_detailed,
            verifier.verify_email_batch_detailed,
        )
        res = email_domain_verifier.verify_email_batch_detailed(["bad"])
        self.assertEqual(res[0]["status"], "invalid_syntax")


if __name__ == "__main__":
    unittest.main()
