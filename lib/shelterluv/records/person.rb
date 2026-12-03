# frozen_string_literal: true

module Shelterluv
  # A person, as the people feed and the person endpoint describe one.
  # `internal_id` is Shelterluv's stable key; `id` is the number shown on
  # the person's profile, without the shelter prefix.
  class Person < Record
    attribute :internal_id, "Internal-ID"
    attribute :id, "ID"
    attribute :first_name, "Firstname"
    attribute :last_name, "Lastname"
    attribute :previous_ids, "PreviousIds", as: [PreviousId]
    attribute :associated, "Associated"
    attribute :street, "Street"
    attribute :apartment, "Apartment"
    attribute :city, "City"
    attribute :state, "State"
    attribute :zip, "Zip"
    attribute :email, "Email"
    attribute :phone, "Phone"
    attribute :animal_ids, "Animal_ids"
    attribute :marketing_consent, "MarketingConsent"

    # The feed doesn't document these, but a shelter's custom person
    # attributes and the Dangerous flag have been seen on records.
    attribute :attributes, "Attributes", as: [Attribute]

    def name = [first_name, last_name].map { |part| part.to_s.strip }.reject(&:empty?).join(" ")

    # The Internal-IDs of the animals the person adopted.
    def adopted_animal_ids = Array(animal_ids).map(&:to_s)
    def adopter? = !adopted_animal_ids.empty?

    # The names of the person's attributes.
    def attribute_names = attributes.map(&:name).compact
  end
end
