# frozen_string_literal: true

require "fiddle"
require "json"
require "rbconfig"

module EmailDomainVerifier
  INCONCLUSIVE_STATUSES = %w[dns_failure timeout cancelled].freeze

  OPTION_KEY_MAP = {
    "workers" => "workers",
    "timeoutMs" => "timeoutMs",
    "timeout_ms" => "timeoutMs",
    "maxRetries" => "maxRetries",
    "max_retries" => "maxRetries",
    "retryDelayMs" => "retryDelayMs",
    "retry_delay_ms" => "retryDelayMs",
    "batchTimeoutMs" => "batchTimeoutMs",
    "batch_timeout_ms" => "batchTimeoutMs",
    "checkDisposable" => "checkDisposable",
    "check_disposable" => "checkDisposable",
    "disposableDomains" => "disposableDomains",
    "disposable_domains" => "disposableDomains"
  }.freeze

  @mutex = Mutex.new
  @binding = nil

  module_function

  def resolve_library_path
    base_dir = File.expand_path("..", __dir__)
    host_os = RbConfig::CONFIG["host_os"].to_s.downcase
    os_name, ext =
      case host_os
      when /mswin|mingw|cygwin/
        %w[windows dll]
      when /darwin/
        %w[darwin dylib]
      else
        %w[linux so]
      end

    host_cpu = RbConfig::CONFIG["host_cpu"].to_s.downcase
    arch_name =
      case host_cpu
      when "x86_64", "amd64", "x64"
        "x64"
      when "arm64", "aarch64"
        "arm64"
      else
        host_cpu
      end

    candidates = [
      File.join(base_dir, "libverifier-#{os_name}-#{arch_name}.#{ext}"),
      File.join(base_dir, "bin", "libverifier-#{os_name}-#{arch_name}.#{ext}"),
      File.join(base_dir, "libverifier.#{ext}")
    ]

    found = candidates.find { |candidate| File.file?(candidate) }
    return found if found

    searched = candidates.map { |c| "  - #{c}" }.join("\n")
    raise LoadError, "Native library not found for #{os_name}-#{arch_name}. Looked in:\n#{searched}"
  end

  def binding_handle
    return @binding if @binding

    @mutex.synchronize do
      return @binding if @binding

      lib = Fiddle.dlopen(resolve_library_path)
      verify_fn = Fiddle::Function.new(
        lib["Verify"],
        [Fiddle::TYPE_VOIDP],
        Fiddle::TYPE_INT
      )
      verify_batch_fn = Fiddle::Function.new(
        lib["VerifyBatch"],
        [Fiddle::TYPE_VOIDP],
        Fiddle::TYPE_VOIDP
      )
      verify_batch_opts_fn =
        begin
          Fiddle::Function.new(
            lib["VerifyBatchWithOptions"],
            [Fiddle::TYPE_VOIDP, Fiddle::TYPE_VOIDP],
            Fiddle::TYPE_VOIDP
          )
        rescue Fiddle::DLError
          nil
        end

      free_sym =
        begin
          lib["FreeCString"]
        rescue Fiddle::DLError
          lib["FreeResult"]
        end
      free_fn = Fiddle::Function.new(free_sym, [Fiddle::TYPE_VOIDP], Fiddle::TYPE_VOID)

      @binding = {
        verify: verify_fn,
        verify_batch: verify_batch_fn,
        verify_batch_opts: verify_batch_opts_fn,
        free: free_fn
      }.freeze
    end
  end
  private_class_method :binding_handle

  def normalize_batch_options(options)
    return nil if options.nil?
    raise TypeError, "options must be a Hash or nil" unless options.is_a?(Hash)

    normalized = {}
    options.each do |key, value|
      next if value.nil?

      mapped = OPTION_KEY_MAP[key.to_s]
      next unless mapped

      normalized[mapped] = value
    end

    normalized.empty? ? nil : normalized
  end
  private_class_method :normalize_batch_options

  def verify_email(email)
    verify_email_code(email) == 1
  end

  def verify_email_code(email)
    raise TypeError, "email must be a String" unless email.is_a?(String)

    utf8 = email.encode("UTF-8")
    return 0 if utf8.include?("\0")

    binding_handle[:verify].call(utf8)
  end

  def verify_emails_batch(emails, options = nil)
    verify_emails_batch_detailed(emails, options).map { |result| result["isValid"] == true }
  end

  def verify_emails_batch_detailed(emails, options = nil)
    raise TypeError, "emails must be an Array" unless emails.is_a?(Array)

    normalized_options = normalize_batch_options(options)
    payload = JSON.generate(emails.map(&:to_s))

    handle = binding_handle
    ptr =
      if normalized_options.nil?
        handle[:verify_batch].call(payload)
      else
        if handle[:verify_batch_opts].nil?
          raise RuntimeError, "Loaded native library does not export VerifyBatchWithOptions; rebuild libverifier to pass options"
        end

        handle[:verify_batch_opts].call(payload, JSON.generate(normalized_options))
      end

    raise RuntimeError, "VerifyBatch returned a null pointer" if ptr.nil? || ptr.null?

    begin
      raw = ptr.to_s.force_encoding("UTF-8")
      JSON.parse(raw)
    ensure
      handle[:free].call(ptr) unless ptr.nil? || ptr.null?
    end
  end

  def summarize_verification(results)
    by_status = {}
    valid = 0

    results.each do |result|
      status = (result["status"] || "").to_s
      by_status[status] = (by_status[status] || 0) + 1
      valid += 1 if result["isValid"] == true
    end

    inconclusive = INCONCLUSIVE_STATUSES.sum { |status| by_status[status] || 0 }
    total = results.length

    {
      "total" => total,
      "valid" => valid,
      "invalid" => total - valid,
      "inconclusive" => inconclusive,
      "byStatus" => by_status
    }
  end

  def verify_emails_batch_summary(emails, options = nil)
    summarize_verification(verify_emails_batch_detailed(emails, options))
  end
end
