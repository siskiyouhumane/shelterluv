# frozen_string_literal: true

module Shelterluv
  module Resources
    # Every vaccine scheduled or given by the shelter.
    class Vaccines < Base
      PATH = "api/v1/vaccines"
      SCOPE = "vaccines"

      # One page. `status:` is "completed" (the default, newest first),
      # "scheduled" (soonest first) or "overdue".
      def list(**params) = page_of(PATH, params, key: "vaccines", record: Vaccine)

      # Every vaccine matching the filter, page after page.
      def each(**params, &) = each_of(PATH, params, key: "vaccines", record: Vaccine, &)
    end
  end
end
