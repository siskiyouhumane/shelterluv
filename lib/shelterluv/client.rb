# frozen_string_literal: true

module Shelterluv
  # The entry point: one client per API key.
  #
  #   client = Shelterluv::Client.new(api_key: ENV.fetch("SHELTERLUV_API_KEY"))
  #   client.animals.each(status_type: "publishable") { |animal| puts animal.name }
  #   client.people.each(type: "adopter", from: Time.utc(2026, 1, 1)) { |person| puts person.email }
  #
  # Keys are created in Shelterluv under Configuration, Integrations, API
  # Keys, and each is scoped to the feeds it may read. The API is read-only.
  class Client
    DEFAULT_BASE_URL = "https://new.shelterluv.com"

    attr_reader :http

    # `base_url` is where the API lives; the versioned path is added per
    # request. The rest tunes retries and timeouts: see HTTP.
    def initialize(api_key:, base_url: DEFAULT_BASE_URL, **http_options)
      @http = HTTP.new(base_url: base_url, token: api_key, **http_options)
    end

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
