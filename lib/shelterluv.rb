# frozen_string_literal: true

require_relative "shelterluv/version"
require_relative "shelterluv/errors"
require_relative "shelterluv/params"
require_relative "shelterluv/http"
require_relative "shelterluv/record"
require_relative "shelterluv/page"
require_relative "shelterluv/records/animal"
require_relative "shelterluv/records/person"
require_relative "shelterluv/records/event"
require_relative "shelterluv/records/vaccine"
require_relative "shelterluv/records/partner"
require_relative "shelterluv/resources/base"
require_relative "shelterluv/resources/animals"
require_relative "shelterluv/resources/events"
require_relative "shelterluv/resources/people"
require_relative "shelterluv/resources/vaccines"
require_relative "shelterluv/resources/partners"
require_relative "shelterluv/client"
require_relative "shelterluv/configuration"

# A Ruby client for the Shelterluv API.
module Shelterluv
end
