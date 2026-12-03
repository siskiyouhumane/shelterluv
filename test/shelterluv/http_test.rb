# frozen_string_literal: true

require "test_helper"

module Shelterluv
  class HTTPTest < Minitest::Test
    BASE = "https://sl.example.test"

    def setup
      @sleeps = []
      @http = HTTP.new(base_url: BASE, token: "s3cret", max_retries: 2, sleeper: ->(seconds) { @sleeps << seconds })
    end

    def test_get_sends_the_token_and_returns_parsed_json
      request = stub_request(:get, "#{BASE}/api/v1/things")
                .with(headers: { "Authorization" => "Bearer s3cret", "Accept" => "application/json",
                                 "User-Agent" => "shelterluv-ruby/#{VERSION}" })
                .to_return(json_response({ "ok" => true }))

      assert_equal({ "ok" => true }, @http.get("api/v1/things"))
      assert_requested request
    end

    def test_get_encodes_query_parameters_dropping_nils_and_writing_times_as_unix_timestamps
      request = stub_request(:get, "#{BASE}/api/v1/things")
                .with(query: { "limit" => "2", "q" => "a b", "since" => "1704164645" })
                .to_return(json_response([]))

      @http.get("api/v1/things", limit: 2, q: "a b", since: Time.utc(2024, 1, 2, 3, 4, 5), missing: nil)

      assert_requested request
    end

    def test_paths_are_joined_onto_the_base_path_with_or_without_slashes
      stub_request(:get, "#{BASE}/api/v1/things/7").to_return(json_response({}))

      HTTP.new(base_url: "#{BASE}/", token: "t").get("/api/v1/things/7")
      @http.get("api/v1/things/7")

      assert_requested :get, "#{BASE}/api/v1/things/7", times: 2
    end

    def test_a_base_url_with_a_path_keeps_it
      stub_request(:get, "https://proxy.example.test/givebutter/api/v1/things").to_return(json_response({}))

      HTTP.new(base_url: "https://proxy.example.test/givebutter", token: "t").get("api/v1/things")

      assert_requested :get, "https://proxy.example.test/givebutter/api/v1/things"
    end

    def test_every_verb_sends_json_bodies
      stub_request(:post, "#{BASE}/api/v1/things").to_return(json_response({ "id" => 1 }))
      stub_request(:put, "#{BASE}/api/v1/things/1").to_return(json_response({ "id" => 1 }))
      stub_request(:patch, "#{BASE}/api/v1/things/1").to_return(json_response({ "id" => 1 }))
      stub_request(:delete, "#{BASE}/api/v1/things/1").to_return(status: 204, body: "")

      @http.post("api/v1/things", { name: "Pat" })
      @http.put("api/v1/things/1", { name: "Sam" })
      @http.patch("api/v1/things/1")

      assert_nil @http.delete("api/v1/things/1")
      json = { "Content-Type" => "application/json" }

      assert_requested :post, "#{BASE}/api/v1/things", body: '{"name":"Pat"}', headers: json
      assert_requested :put, "#{BASE}/api/v1/things/1", body: '{"name":"Sam"}', headers: json
      assert_requested(:patch, "#{BASE}/api/v1/things/1") { |request| request.body.to_s.empty? }
    end

    def test_an_empty_success_body_is_nil
      stub_request(:post, "#{BASE}/api/v1/things").to_return(status: 204, body: "")

      assert_nil @http.post("api/v1/things", {})
    end

    def test_waits_for_retry_after_when_rate_limited_then_succeeds
      stub_request(:get, "#{BASE}/api/v1/things")
        .to_return({ status: 429, headers: { "Retry-After" => "7" } }, json_response({ "ok" => true }))

      assert_equal({ "ok" => true }, @http.get("api/v1/things"))
      assert_equal [7], @sleeps
    end

    def test_backs_off_further_each_time_without_retry_after
      stub_request(:get, "#{BASE}/api/v1/things").to_return({ status: 503 }, { status: 502 }, json_response({}))

      @http.get("api/v1/things")

      assert_equal [5, 10], @sleeps
    end

    def test_never_sleeps_longer_than_the_cap
      stub_request(:get, "#{BASE}/api/v1/things")
        .to_return({ status: 429, headers: { "Retry-After" => "86400" } }, json_response({}))

      @http.get("api/v1/things")

      assert_equal [HTTP::MAX_WAIT], @sleeps
    end

    def test_gives_up_on_rate_limiting_after_the_retry_limit
      stub_request(:get, "#{BASE}/api/v1/things").to_return(status: 429, headers: { "Retry-After" => "1" })

      error = assert_raises(RateLimitError) { @http.get("api/v1/things") }

      assert_equal 429, error.status
      assert_equal [1, 1], @sleeps
      assert_requested :get, "#{BASE}/api/v1/things", times: 3
    end

    def test_a_persistent_server_failure_is_a_server_error
      stub_request(:get, "#{BASE}/api/v1/things").to_return(status: 500, body: "boom")

      error = assert_raises(ServerError) { @http.get("api/v1/things") }

      assert_equal 500, error.status
      assert_equal "boom", error.body
    end

    def test_a_rejected_key_is_an_authentication_error_and_is_not_retried
      stub_request(:get,
                   "#{BASE}/api/v1/things").to_return(json_response({ "message" => "Unauthenticated." }, status: 401))

      error = assert_raises(AuthenticationError) { @http.get("api/v1/things") }

      assert_equal "Shelterluv responded with HTTP 401: Unauthenticated.", error.message
      assert_empty @sleeps
    end

    def test_each_client_error_status_has_its_own_class
      { 403 => AuthorizationError, 404 => NotFoundError, 422 => ValidationError,
        418 => ClientError }.each do |status, klass|
        stub_request(:get, "#{BASE}/api/v1/things")
          .to_return(json_response({ "message" => "no" }, status: status))

        error = assert_raises(klass) { @http.get("api/v1/things") }

        assert_kind_of APIError, error
        assert_equal status, error.status
      end
    end

    def test_a_validation_failure_carries_the_body_and_message
      body = { "success" => 0, "error_message" => "The selected status type is invalid." }
      stub_request(:get, "#{BASE}/api/v1/things").to_return(json_response(body, status: 422))

      error = assert_raises(ValidationError) { @http.get("api/v1/things") }

      assert_equal body, error.body
      assert_includes error.message, "The selected status type is invalid."
    end

    def test_a_rejected_key_reads_shelterluvs_error_message_field
      body = { "success" => 0, "error_message" => "Invalid API key" }
      stub_request(:get, "#{BASE}/api/v1/things").to_return(json_response(body, status: 401))

      error = assert_raises(AuthenticationError) { @http.get("api/v1/things") }

      assert_equal "Shelterluv responded with HTTP 401: Invalid API key", error.message
    end

    def test_an_error_with_a_non_json_body_still_reports_the_status
      stub_request(:get, "#{BASE}/api/v1/things").to_return(status: 404, body: "<html>Not Found</html>")

      error = assert_raises(NotFoundError) { @http.get("api/v1/things") }

      assert_includes error.message, "HTTP 404"
      assert_kind_of Hash, error.headers
    end

    def test_error_messages_never_contain_the_token
      stub_request(:get, "#{BASE}/api/v1/things").to_return(status: 401, body: "")

      error = assert_raises(AuthenticationError) { @http.get("api/v1/things") }

      refute_includes error.message, "s3cret"
    end

    def test_a_timeout_is_a_connection_error_naming_the_host
      stub_request(:get, "#{BASE}/api/v1/things").to_timeout

      error = assert_raises(ConnectionError) { @http.get("api/v1/things") }

      assert_includes error.message, "sl.example.test"
    end

    def test_a_refused_connection_is_a_connection_error
      stub_request(:get, "#{BASE}/api/v1/things").to_raise(Errno::ECONNREFUSED)

      assert_raises(ConnectionError) { @http.get("api/v1/things") }
    end

    def test_the_user_agent_can_be_replaced
      stub_request(:get,
                   "#{BASE}/api/v1/things").with(headers: { "User-Agent" => "myapp/2" }).to_return(json_response({}))

      HTTP.new(base_url: BASE, token: "t", user_agent: "myapp/2").get("api/v1/things")

      assert_requested :get, "#{BASE}/api/v1/things", headers: { "User-Agent" => "myapp/2" }
    end
  end
end
