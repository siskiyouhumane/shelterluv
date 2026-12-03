# frozen_string_literal: true

require_relative "lib/shelterluv/version"

Gem::Specification.new do |spec|
  spec.name = "shelterluv"
  spec.version = Shelterluv::VERSION
  spec.authors = ["Siskiyou Humane Society"]

  spec.summary = "Ruby client for the Shelterluv API."
  spec.description = <<~DESCRIPTION
    A dependency-free Ruby client for the Shelterluv animal shelter
    software's REST API: animals, people, events, vaccines and partners,
    with automatic pagination, rate-limit retries and typed records.
  DESCRIPTION
  spec.homepage = "https://github.com/siskiyouhumane/shelterluv"
  spec.license = "MIT"
  spec.required_ruby_version = ">= 3.2"

  spec.metadata["source_code_uri"] = spec.homepage
  spec.metadata["changelog_uri"] = "#{spec.homepage}/blob/main/CHANGELOG.md"
  spec.metadata["rubygems_mfa_required"] = "true"

  spec.files = Dir["lib/**/*.rb", "LICENSE", "README.md", "CHANGELOG.md"]
  spec.require_paths = ["lib"]
end
