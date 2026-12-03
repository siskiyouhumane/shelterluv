# frozen_string_literal: true

module Shelterluv
  # Base class for every error this gem raises on purpose.
  class Error < StandardError; end

  # The request never got an answer: DNS, TLS, a timeout, a dropped socket.
  class ConnectionError < Error; end

  # Shelterluv answered with something other than success. `status` is the
  # HTTP status, `body` the parsed JSON (or the raw text when it wasn't
  # JSON), and `headers` the response headers. Shelterluv also reports some
  # failures inside a 200 as { "success" => 0, "error_message" => ... };
  # those raise an APIError with status 200.
  class APIError < Error
    attr_reader :status, :body, :headers

    def initialize(status:, body: nil, headers: {}, message: nil)
      @status = status
      @body = body
      @headers = headers
      super(["Shelterluv responded with HTTP #{status}", message || detail].compact.join(": "))
    end

    private

    def detail
      text = body.is_a?(Hash) ? (body["error_message"] || body["message"] || body["error"]) : body
      text = text.to_s.strip
      text.empty? ? nil : text[0, 200]
    end
  end

  # A 4xx: the request was wrong, so sending it again won't help.
  class ClientError < APIError; end

  # 401: the API key is missing, wrong or revoked.
  class AuthenticationError < ClientError; end

  # 403: the key is valid but lacks the scope for this feed. Shelterluv keys
  # are scoped per feed (animals, people, events, vaccines, partners) and
  # a feed outside the scope answers an empty 403.
  class AuthorizationError < ClientError; end

  # 404: no such record.
  class NotFoundError < ClientError; end

  # 422: a parameter was rejected, such as an unknown status_type.
  class ValidationError < ClientError; end

  # 429 even after waiting and retrying: Shelterluv allows 300 requests a
  # minute per key.
  class RateLimitError < ClientError; end

  # A 5xx that persisted through every retry.
  class ServerError < APIError; end

  # Which error each status raises.
  module Errors
    BY_STATUS = { 401 => AuthenticationError, 403 => AuthorizationError, 404 => NotFoundError,
                  422 => ValidationError, 429 => RateLimitError }.freeze

    def self.for(status)
      BY_STATUS.fetch(status) { status >= 500 ? ServerError : ClientError }
    end
  end
end
