# frozen_string_literal: true

module Shelterluv
  # The entry point: one client per API key, or `Shelterluv.client` once
  # the gem is configured.
  #
  #   client = Shelterluv::Client.new(api_key: ENV.fetch("SHELTERLUV_API_KEY"))
  #   client.animals.each(status_type: "publishable") { |animal| puts animal.name }
  #   client.people.each(type: "adopter", from: Time.utc(2026, 1, 1)) { |person| puts person.email }
  #
  # Keys are created in Shelterluv under Configuration, Integrations, API
  # Keys, and each is scoped to the feeds it may read. The API is read-only.
  class Client
    attr_reader :http

    # Every argument defaults to Shelterluv.configuration, so `Client.new` alone
    # works once the gem is configured. `base_url` is where the API lives;
    # the versioned path is added per request. The rest tunes retries,
    # timeouts and logging: see HTTP.
    def initialize(**options)
      options = Shelterluv.configuration.to_h.merge(options)
      api_key = options.delete(:api_key).to_s
      raise ArgumentError, NO_KEY if api_key.strip.empty?

      @http = HTTP.new(token: api_key, **options)
    end

    NO_KEY = "Shelterluv needs an API key: pass api_key: to Client.new, or set it with Shelterluv.configure " \
             "(or the SHELTERLUV_API_KEY environment variable, if your application reads it)."

    def animals = @animals ||= Resources::Animals.new(self)
    def events = @events ||= Resources::Events.new(self)
    def people = @people ||= Resources::People.new(self)
    def vaccines = @vaccines ||= Resources::Vaccines.new(self)
    def partners = @partners ||= Resources::Partners.new(self)

    # A raw request, for an endpoint this gem doesn't know yet. The path is
    # relative to the host ("api/v1/people"); the answer is parsed JSON.
    def get(path, params = {}) = http.get(path, params)
  end
end
