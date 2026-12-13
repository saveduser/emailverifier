# frozen_string_literal: true

require "json"
require_relative "../lib/email_domain_verifier"

def assert_equal(expected, actual, message = nil)
  return if expected == actual

  prefix = message ? "#{message}: " : ""
  raise "#{prefix}Expected #{expected.inspect}, got #{actual.inspect}"
end

vectors_path = File.expand_path("../../contract_tests/vectors.json", __dir__)
vectors = JSON.parse(File.read(vectors_path, encoding: "UTF-8"))

tests = {
  "single verification returns boolean and raw code" => lambda do
    vectors["singleInvalidSyntax"].each do |invalid|
      valid = EmailDomainVerifier.verify_email(invalid)
      assert_equal(false, valid, "verify_email(#{invalid.inspect})")
      assert_equal(0, EmailDomainVerifier.verify_email_code(invalid), "verify_email_code(#{invalid.inspect})")
    end
  end,
  "empty batch returns empty array" => lambda do
    assert_equal([], EmailDomainVerifier.verify_emails_batch([]))
    assert_equal([], EmailDomainVerifier.verify_emails_batch_detailed([]))
  end,
  "invalid syntax batch preserves order and schema with and without options" => lambda do
    inputs = vectors["invalidSyntaxBatch"]
    snake_options = {
      workers: 2,
      timeout_ms: 500,
      max_retries: 0,
      retry_delay_ms: 10,
      batch_timeout_ms: 5000,
      check_disposable: true,
      disposable_domains: ["temp.example"]
    }

    [nil, vectors["batchOptions"], snake_options].each do |opts|
      booleans = EmailDomainVerifier.verify_emails_batch(inputs, opts)
      assert_equal(Array.new(inputs.length, false), booleans)

      detailed = EmailDomainVerifier.verify_emails_batch_detailed(inputs, opts)
      assert_equal(inputs.length, detailed.length)

      detailed.each_with_index do |item, idx|
        assert_equal(inputs[idx], item["email"])
        assert_equal(false, item["isSyntaxValid"])
        assert_equal(false, item["domainExists"])
        assert_equal(false, item["hasMXRecords"])
        assert_equal(false, item["isValid"])
        assert_equal("invalid_syntax", item["status"])
      end

      expected_summary = {
        "total" => inputs.length,
        "valid" => 0,
        "invalid" => inputs.length,
        "inconclusive" => 0,
        "byStatus" => { "invalid_syntax" => inputs.length }
      }
      assert_equal(expected_summary, EmailDomainVerifier.verify_emails_batch_summary(inputs, opts))
    end
  end,
  "summarize_verification aggregates all statuses consistently" => lambda do
    summary = EmailDomainVerifier.summarize_verification(vectors["summarySample"]["results"])
    assert_equal(vectors["summarySample"]["expectedSummary"], summary)
  end,
  "invalid options raise TypeError" => lambda do
    raised = false
    begin
      EmailDomainVerifier.verify_emails_batch(["bad"], "not-a-hash")
    rescue TypeError
      raised = true
    end
    assert_equal(true, raised, "Expected TypeError for non-Hash options")
  end
}

failures = 0
tests.each do |name, fn|
  begin
    fn.call
    puts "PASS: #{name}"
  rescue StandardError => e
    failures += 1
    warn "FAIL: #{name}: #{e.message}"
  end
end

puts "Ran #{tests.length} tests (#{failures} failed)"
exit(failures.positive? ? 1 : 0)
