# frozen_string_literal: true

module Shelterluv
  module Resources
    # Every animal the shelter ever took in. Shelterluv serves this feed
    # from a cache refreshed every 30 minutes, so a change to an existing
    # animal can take that long to show; new animals show at once.
    class Animals < Base
      PATH = "api/v1/animals"
      SCOPE = "animals"

      # One page. `status_type:` is "in custody" (the shelter's current
      # inventory) or "publishable" (animals marked to publish, usually
      # those up for adoption). `since:` (a Time or Unix timestamp) keeps
      # animals with an intake after that moment, or, with `sort:
      # "updated_at"`, those updated since. `limit:` (up to 100) and
      # `offset:` page.
      def list(**params) = page_of(PATH, params, key: "animals", record: Animal)

      # Every animal matching the filters, page after page.
      def each(**params, &) = each_of(PATH, params, key: "animals", record: Animal, &)

      # One animal by its Internal-ID.
      def find(id) = one(path(PATH, id), record: Animal)

      def events(animal_id) = AnimalEvents.new(client, animal_id)
      def vaccines(animal_id) = AnimalVaccines.new(client, animal_id)
    end

    # The intake and outcome events of one animal.
    class AnimalEvents < Base
      SCOPE = "events"

      def initialize(client, animal_id)
        super(client)
        @animal_id = animal_id
      end

      # `since:` keeps events after that moment.
      def list(**params) = page_of(scoped_path, params, key: "events", record: Event)
      def each(**params, &) = each_of(scoped_path, params, key: "events", record: Event, &)

      private

      def scoped_path = path(Animals::PATH, @animal_id, "events")
    end

    # The vaccines scheduled or given to one animal.
    class AnimalVaccines < Base
      SCOPE = "vaccines"

      def initialize(client, animal_id)
        super(client)
        @animal_id = animal_id
      end

      # `status:` is "completed" (the default), "scheduled" or "overdue".
      def list(**params) = page_of(scoped_path, params, key: "vaccines", record: Vaccine)
      def each(**params, &) = each_of(scoped_path, params, key: "vaccines", record: Vaccine, &)

      private

      def scoped_path = path(Animals::PATH, @animal_id, "vaccines")
    end
  end
end
