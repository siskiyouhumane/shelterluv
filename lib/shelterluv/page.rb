# frozen_string_literal: true

module Shelterluv
  # One page of a feed: the records, whether more follow, and the total.
  # Shelterluv pages by `offset` and `limit`, up to 100 records a page.
  class Page
    include Enumerable

    attr_reader :data, :total_count, :offset

    # Builds a page from a response body. Shelterluv wraps each page as
    # { "people" => [...], "has_more" => true, "total_count" => 1234 },
    # though its published schema describes a bare array; both are read. A
    # body that says `"success" => 0` is a failure Shelterluv sent as a 200.
    # The block fetches the following page.
    def self.from(body, key:, record:, offset: 0, limit: nil, &fetch)
      raise APIError.new(status: 200, body: body) unless body.is_a?(Array) || success?(body)

      envelope = body.is_a?(Hash) ? body : {}
      records = (body.is_a?(Hash) ? Array(body[key]) : body).grep(Hash).map { |item| record.new(item) }
      has_more = envelope.key?("has_more") ? Record::TRUE_VALUES.include?(envelope["has_more"]) : nil
      new(records, has_more: has_more, total_count: envelope["total_count"], offset: offset, limit: limit, &fetch)
    end

    def self.success?(body) = body.is_a?(Hash) && body["success"].to_s != "0"

    # `has_more` is what Shelterluv said; nil when it said nothing, in which
    # case a page that reached the limit is taken to have more.
    def initialize(data, has_more: nil, total_count: nil, offset: 0, limit: nil, &fetch)
      @data = data.freeze
      @has_more = has_more
      @total_count = total_count
      @offset = offset
      @limit = limit
      @fetch = fetch
    end

    def each(&) = data.each(&)
    def size = data.size
    def empty? = data.empty?

    def has_more? # rubocop:disable Naming/PredicatePrefix -- the API's own name for it
      return @has_more unless @has_more.nil?

      !@limit.nil? && size >= @limit
    end
    alias next_page? has_more?

    # The following page, fetched now; nil after the last.
    def next_page
      next_page? && @fetch ? @fetch.call : nil
    end
  end
end
