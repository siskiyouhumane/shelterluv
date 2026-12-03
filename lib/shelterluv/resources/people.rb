# frozen_string_literal: true

module Shelterluv
  module Resources
    # Everyone with a record: adopters, fosters, volunteers, donors, surrenderers.
    class People < Base
      PATH = "api/v1/people"
      SCOPE = "people"

      # One page, most recently added first. `type: "adopter"` keeps only
      # people who have adopted. `from:` (a Time or Unix timestamp) keeps
      # people added since that moment, or, with `type: "adopter"`, people
      # who adopted since it. `limit:` (up to 100) and `offset:` page.
      def list(**params) = page_of(PATH, params, key: "people", record: Person)

      # Everyone matching the filters, page after page.
      def each(**params, &) = each_of(PATH, params, key: "people", record: Person, &)

      # One person by their Internal-ID.
      def find(id) = one(path(PATH, id), record: Person)
    end
  end
end
