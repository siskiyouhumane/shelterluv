# frozen_string_literal: true

require "json"
require "net/http"
require "openssl"
require "uri"

module Shelterluv
  # JSON over HTTPS with a bearer token. It parses JSON, waits out rate
  # limits and passing server failures, and turns every failure into a
  # Shelterluv error. Paths are relative to the base URL.
  class HTTP
    VERBS = { get: Net::HTTP::Get, post: Net::HTTP::Post, put: Net::HTTP::Put, patch: Net::HTTP::Patch,
              delete: Net::HTTP::Delete }.freeze
    RETRIABLE = [429, 500, 502, 503, 504].freeze
    NETWORK_ERRORS = [SocketError, SystemCallError, Timeout::Error, OpenSSL::SSL::SSLError, EOFError].freeze
    DEFAULT_WAIT = 5
    MAX_WAIT = 120

    # `logger` gets a line per request at debug and a line per retry at
    # warn; the token and the bodies are never logged.
    def initialize(base_url:, token:, max_retries: 4, open_timeout: 15, read_timeout: 60,
                   user_agent: "shelterluv-ruby/#{VERSION}", logger: nil, sleeper: Kernel.method(:sleep))
      @base = URI(base_url.end_with?("/") ? base_url : "#{base_url}/")
      @token = token
      @max_retries = max_retries
      @open_timeout = open_timeout
      @read_timeout = read_timeout
      @user_agent = user_agent
      @logger = logger
      @sleeper = sleeper
    end

    def get(path, params = {})
      uri = uri_for(path)
      query = Params.query(params)
      uri.query = URI.encode_www_form(query) unless query.empty?
      perform(:get, uri)
    end

    def post(path, body = nil) = perform(:post, uri_for(path), body)
    def put(path, body = nil) = perform(:put, uri_for(path), body)
    def patch(path, body = nil) = perform(:patch, uri_for(path), body)
    def delete(path) = perform(:delete, uri_for(path))

    private

    def uri_for(path)
      URI.join(@base, path.delete_prefix("/"))
    end

    def perform(verb, uri, body = nil)
      started = Process.clock_gettime(Process::CLOCK_MONOTONIC)
      response = with_retries { deliver(build_request(verb, uri, body)) }
      log_request(verb, uri, response, started)
      parsed = parse(response.body)
      return parsed if response.is_a?(Net::HTTPSuccess)

      raise Errors.for(response.code.to_i).new(status: response.code.to_i, body: parsed, headers: response.to_hash)
    end

    def build_request(verb, uri, body)
      request = VERBS.fetch(verb).new(uri)
      request["Authorization"] = "Bearer #{@token}"
      request["Accept"] = "application/json"
      request["User-Agent"] = @user_agent
      unless body.nil?
        request["Content-Type"] = "application/json"
        request.body = JSON.generate(body)
      end
      request
    end

    def deliver(request)
      uri = request.uri
      Net::HTTP.start(uri.host, uri.port, use_ssl: uri.scheme == "https", open_timeout: @open_timeout,
                                          read_timeout: @read_timeout) do |http|
        http.request(request)
      end
    rescue *NETWORK_ERRORS => e
      raise ConnectionError, "Could not reach Shelterluv (#{uri.host}): #{e.message}"
    end

    # Runs the block, sleeping and trying again while the server is rate
    # limiting us or failing transiently. Returns the last response either way.
    def with_retries
      retries = 0
      loop do
        response = yield
        return response unless RETRIABLE.include?(response.code.to_i) && retries < @max_retries

        retries += 1
        seconds = wait_for(response, retries)
        log(:warn) do
          "Shelterluv answered #{response.code}; waiting #{seconds}s before retry #{retries} of #{@max_retries}"
        end
        @sleeper.call(seconds)
      end
    end

    # Honour Retry-After when the server sends one; otherwise back off.
    def wait_for(response, retries)
      seconds = Integer(response["Retry-After"], exception: false) || (DEFAULT_WAIT * retries)
      seconds.clamp(1, MAX_WAIT)
    end

    def log(level, &)
      @logger&.public_send(level, &)
    end

    def log_request(verb, uri, response, started)
      log(:debug) do
        seconds = (Process.clock_gettime(Process::CLOCK_MONOTONIC) - started).round(2)
        "#{verb.to_s.upcase} #{uri.request_uri} #{response.code} (#{seconds}s)"
      end
    end

    def parse(text)
      return nil if text.to_s.strip.empty?

      JSON.parse(text)
    rescue JSON::ParserError
      text
    end
  end
end
