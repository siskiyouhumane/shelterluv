# frozen_string_literal: true

# The gem's shared configuration: see Configuration below.
module Shelterluv
  # Settings shared by every client made without its own: the API key, the
  # host, retries, timeouts and a logger. Set them once, in an initializer
  # or at the top of a script:
  #
  #   Shelterluv.configure do |config|
  #     config.api_key = ENV.fetch("SHELTERLUV_API_KEY")
  #     config.logger = Rails.logger
  #   end
  #   Shelterluv.client.animals.each { |record| ... }
  #
  # A client made with `Client.new` takes these as its defaults and
  # overrides any of them with its own arguments.
  class Configuration
    DEFAULT_BASE_URL = "https://new.shelterluv.com"

    attr_accessor :api_key, :base_url, :max_retries, :open_timeout, :read_timeout, :user_agent, :logger

    def initialize
      @base_url = DEFAULT_BASE_URL
    end

    # The settings a client is built from, minus any left unset.
    def to_h
      { api_key: api_key, base_url: base_url, max_retries: max_retries, open_timeout: open_timeout,
        read_timeout: read_timeout, user_agent: user_agent, logger: logger }.compact
    end
  end

  class << self
    def configuration = @configuration ||= Configuration.new

    # Yields the configuration to set. The shared client is rebuilt from it
    # on its next use.
    def configure
      yield configuration
      @client = nil
      configuration
    end

    # One client built from the configuration, kept for reuse.
    def client = @client ||= Client.new

    # Forgets the configuration and the shared client.
    def reset!
      @configuration = nil
      @client = nil
    end
  end
end
