Gem::Specification.new do |spec|
  spec.name = "email_domain_verifier"
  spec.version = "1.4.0"
  spec.authors = ["saveduser"]
  spec.summary = "High-performance domain-level email verification powered by a Go shared native library."
  spec.description = <<~DESC
    Verifies domain-level DNS mail routing (syntax, IDNA normalization, NXDOMAIN,
    MX records, SMTP implicit-MX A/AAAA fallback, and optional disposable-domain
    checks) via a compiled Go native library using Ruby's built-in Fiddle FFI.
  DESC
  spec.homepage = "https://github.com/saveduser/emailverifier"
  spec.license = "ISC"
  spec.required_ruby_version = ">= 3.0"

  spec.files = Dir[
    "lib/**/*.rb",
    "README.md",
    "LICENSE",
    "libverifier*.so",
    "libverifier*.dll",
    "libverifier*.dylib",
    "libverifier.h",
    "bin/**/*"
  ]
  spec.require_paths = ["lib"]
end
