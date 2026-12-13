# frozen_string_literal: true

require "csv"
require "net/http"
require "tempfile"
require "uri"
require "zip"
require_relative "../lib/email_domain_verifier"

DATASET_URL = "https://s3-us-west-1.amazonaws.com/umbrella-static/top-1m.csv.zip"

def parse_positive_int(raw, fallback)
  val = Integer(raw, 10)
  val >= 1 ? val : fallback
rescue ArgumentError, TypeError
  fallback
end

def fetch_domains(limit)
  payload = Net::HTTP.get(URI(DATASET_URL))
  domains = []
  seen = {}

  Tempfile.create(["umbrella-", ".zip"]) do |tmp|
    tmp.binmode
    tmp.write(payload)
    tmp.flush

    Zip::File.open(tmp.path) do |archive|
      entry = archive.entries.find { |e| e.name.end_with?(".csv") }
      raise "zip: no .csv entry found" unless entry

      entry.get_input_stream.each_line do |line|
        record = CSV.parse_line(line)
        next if record.nil? || record.length < 2

        domain = record[1].to_s.strip.downcase
        next if domain.empty? || seen.key?(domain)

        seen[domain] = true
        domains << domain
        break if domains.length >= limit
      end
    end
  end

  domains
end

email_count = parse_positive_int(ARGV[0] || ENV["THROUGHPUT_EMAILS"] || ENV["THROUGHPUT_LIMIT"], 10_000)
unique_domains = parse_positive_int(ARGV[1] || ENV["THROUGHPUT_DOMAINS"], 100)

real_count = unique_domains > 1 ? [1, unique_domains / 2].max : 1
invalid_count = unique_domains - real_count

real_domains = fetch_domains(real_count)
abort("no domains loaded") if real_domains.empty?

domain_pool = real_domains + Array.new(invalid_count) { |i| "nonexistent-#{i}.invalid" }
emails = Array.new(email_count) { |i| "test#{i}@#{domain_pool[i % domain_pool.length]}" }

puts "Loaded #{domain_pool.length} unique domains (#{real_domains.length} real, #{invalid_count} invalid); testing #{emails.length} emails"

start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
results = EmailDomainVerifier.verify_emails_batch_detailed(emails)
elapsed = Process.clock_gettime(Process::CLOCK_MONOTONIC) - start

summary = EmailDomainVerifier.summarize_verification(results)

puts "Total emails: #{emails.length}"
puts "Valid: #{summary['valid']}"
puts "Invalid: #{summary['invalid']}"
puts "Inconclusive: #{summary['inconclusive']}"
puts "Status breakdown:"
%w[valid invalid_syntax domain_not_found no_mx dns_failure timeout cancelled].each do |status|
  count = summary["byStatus"][status] || 0
  puts format("  %-16s %d", status, count) if count.positive?
end

error_samples = results.select { |r| r["error"] && !r["error"].empty? }
unless error_samples.empty?
  puts "Error samples:"
  error_samples.first(3).each { |r| puts "  #{r['email']}: #{r['error']}" }
end

puts format("Time taken: %.3f ms", elapsed * 1000.0)
puts format("Throughput: %.2f emails/sec", emails.length / elapsed)
