# frozen_string_literal: true

$LOAD_PATH.unshift File.expand_path("../lib", __dir__)

require "shelterluv"

require "json"
require "logger"
require "stringio"
require "minitest/autorun"
require "webmock/minitest"

WebMock.disable_net_connect!

module Shelterluv
  module TestSupport
    BASE = "https://new.shelterluv.com"

    def client = @client ||= Client.new(api_key: "sl-key", sleeper: ->(_) {})

    def json_response(body, status: 200, headers: {})
      { status: status, body: JSON.generate(body), headers: { "Content-Type" => "application/json" }.merge(headers) }
    end

    # Shelterluv's envelope for one page of a feed.
    def envelope(key, records, has_more: false, total: records.size)
      { "success" => 1, key => records, "has_more" => has_more, "total_count" => total }
    end

    def stub_feed(path, key, records, query: {}, has_more: false)
      stub_request(:get, "#{BASE}/#{path}").with(query: hash_including(query.transform_values(&:to_s)))
                                           .to_return(json_response(envelope(key, records, has_more: has_more)))
    end
  end
end

module Minitest
  class Test
    include Shelterluv::TestSupport
  end
end
