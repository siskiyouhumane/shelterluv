# frozen_string_literal: true

module Shelterluv
  module Resources
    # The shelter's intake and outcome events.
    class Events < Base
      PATH = "api/v1/events"
      ALL_PATH = "api/v1/events/all"
      SCOPE = "events"

      # One page. `since:` (a Time or Unix timestamp) keeps events after
      # that moment. By default only events that count toward reporting
      # numbers are listed; `all: true` includes the rest, such as service
      # intakes.
      def list(all: false, **params) = page_of(all ? ALL_PATH : PATH, params, key: "events", record: Event)

      # Every event matching the filters, page after page.
      def each(all: false, **params, &)
        each_of(all ? ALL_PATH : PATH, params, key: "events", record: Event, &)
      end
    end
  end
end
