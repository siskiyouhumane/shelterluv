# frozen_string_literal: true

module Shelterluv
  # A vaccine dose, scheduled or given. Unlike the other feeds, this one
  # names its fields in snake_case.
  class Vaccine < Record
    attribute :id
    attribute :animal_id
    attribute :product
    attribute :type
    attribute :manufacturer
    attribute :lot
    attribute :product_expires_at, as: :time
    attribute :route
    attribute :site
    attribute :notes
    attribute :vaccinated_by
    attribute :completed_at, as: :time
    attribute :scheduled_for, as: :time
    attribute :rabies_tag_number
    attribute :supervising_vet
    attribute :clinic

    def completed? = !self["completed_at"].to_s.strip.empty?
  end
end
