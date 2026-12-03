# frozen_string_literal: true

module Shelterluv
  # A record an event concerns: an Animal, a Person or a Partner, by id.
  class AssociatedRecord < Record
    attribute :type, "Type"
    attribute :id, "Id"
  end

  # The jurisdiction an intake or outcome was recorded under.
  class Jurisdiction < Record
    attribute :id, "Id"
    attribute :name, "Name"
  end

  # An intake, outcome or foster event.
  class Event < Record
    TYPES = %w[Intake.Stray Intake.Transfer Intake.BornInCare Intake.Return Intake.OwnerSurrender Intake.Service
               Intake.FeralWildlife Outcome.Transfer Outcome.Adoption Outcome.Service Outcome.FeralWildlife
               Outcome.ReturnToOwner Outcome.UnassistedDeathInCustody Outcome.Euthanasia Outcome.Lost Foster
               Outcome.Foster Intake.FosterReturn].freeze

    attribute :type, "Type"
    attribute :subtype, "Subtype"
    attribute :time, "Time", as: :time
    attribute :user, "User"
    attribute :associated_records, "AssociatedRecords", as: [AssociatedRecord]
    attribute :jurisdiction, "Jurisdiction", as: Jurisdiction

    def intake? = type.to_s.start_with?("Intake.")
    def outcome? = type.to_s.start_with?("Outcome.")
    def adoption? = type == "Outcome.Adoption"

    # The ids of the associated records of one type ("Animal", "Person", "Partner").
    def ids_of(record_type) = associated_records.select { |record| record.type == record_type }.map(&:id)
    def animal_ids = ids_of("Animal")
    def person_ids = ids_of("Person")
    def partner_ids = ids_of("Partner")
  end
end
