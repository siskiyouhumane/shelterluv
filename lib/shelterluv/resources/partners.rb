# frozen_string_literal: true

module Shelterluv
  module Resources
    # Partner organizations: the other shelters and rescues animals come
    # from and go to. Only one at a time can be read, by the id an event's
    # AssociatedRecords gives.
    class Partners < Base
      PATH = "api/v3/partners"
      SCOPE = "partners"

      def find(id) = one(path(PATH, id), record: Partner)
    end
  end
end
