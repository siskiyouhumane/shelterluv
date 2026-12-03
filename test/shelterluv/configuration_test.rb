# frozen_string_literal: true

require "test_helper"

module Shelterluv
  class ConfigurationTest < Minitest::Test
    def teardown
      Shelterluv.reset!
    end

    def test_a_client_needs_a_key_from_somewhere
      error = assert_raises(ArgumentError) { Client.new }

      assert_includes error.message, "Shelterluv needs an API key"
      assert_raises(ArgumentError) { Client.new(api_key: " ") }
    end

    def test_configure_sets_the_defaults_every_client_starts_from
      stub_request(:get, "https://sl.example.test/api/v1/people/1")
        .with(headers: { "Authorization" => "Bearer cfg-key", "User-Agent" => "app/1" })
        .to_return(json_response({ "Internal-ID" => "1" }))

      Shelterluv.configure do |config|
        config.api_key = "cfg-key"
        config.base_url = "https://sl.example.test"
        config.user_agent = "app/1"
      end

      assert_equal "1", Client.new.people.find(1).internal_id
      assert_equal "cfg-key", Shelterluv.configuration.api_key
    end

    def test_arguments_override_the_configuration
      Shelterluv.configure { |config| config.api_key = "cfg-key" }
      stub_request(:get, "#{BASE}/api/v1/people/1").with(headers: { "Authorization" => "Bearer own-key" })
                                                   .to_return(json_response({ "Internal-ID" => "1" }))

      assert_equal "1", Client.new(api_key: "own-key").people.find(1).internal_id
    end

    def test_the_shared_client_is_kept_until_reconfigured
      Shelterluv.configure { |config| config.api_key = "k" }
      first = Shelterluv.client

      assert_same first, Shelterluv.client
      Shelterluv.configure { |config| config.api_key = "k2" }

      refute_same first, Shelterluv.client
    end

    def test_a_logger_sees_each_request_and_each_retry_but_never_the_key
      lines = []
      logger = Logger.new(StringIO.new)
      logger.formatter = ->(severity, _, _, message) { lines << "#{severity} #{message}" }
      stub_request(:get, "#{BASE}/api/v1/people").with(query: { "offset" => "2" })
                                                 .to_return({ status: 429, headers: { "Retry-After" => "3" } },
                                                            json_response(envelope("people", [])))

      Client.new(api_key: "s3cret", logger: logger, sleeper: ->(_) {}).people.list(offset: 2)

      assert_equal 2, lines.size
      assert_match(/\AWARN Shelterluv answered 429; waiting 3s before retry 1 of 4\z/, lines.first)
      assert_match(%r{\ADEBUG GET /api/v1/people\?offset=2 200 \(\d+\.\d+s\)\z}, lines.last)
      refute_match(/s3cret/, lines.join)
    end
  end
end
