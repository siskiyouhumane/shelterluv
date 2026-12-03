# frozen_string_literal: true

module Shelterluv
  # An attribute set on an animal or a person, such as "Foster-to-Adopt".
  class Attribute < Record
    attribute :internal_id, "Internal-ID"
    attribute :name, "AttributeName"
    flag :publish, "Publish"
  end

  # The person an animal is out with, such as its foster parent.
  class AssociatedPerson < Record
    attribute :first_name, "FirstName"
    attribute :last_name, "LastName"
    attribute :out_at, "OutDateUnixTime", as: :time
    attribute :relationship_type, "RelationshipType"
  end

  # An id another system gave an animal or person.
  class PreviousId < Record
    attribute :value, "IdValue"
    attribute :type, "Type"
    attribute :issuing_shelter, "IssuingShelter"
  end

  # A microchip implanted in an animal.
  class Microchip < Record
    attribute :id, "Id"
    attribute :issuer, "Issuer"
    attribute :implanted_at, "ImplantUnixTime", as: :time
  end

  # The fee group an animal is adopted under.
  class AdoptionFeeGroup < Record
    attribute :id, "Id"
    attribute :name, "Name"
    attribute :price, "Price"
    attribute :discount, "Discount"
    attribute :tax, "Tax"
    flag :variable, "IsVariable"
  end

  # A published video of an animal.
  class Video < Record
    attribute :video_id, "VideoId"
    attribute :embed_url, "EmbedUrl"
    attribute :youtube_url, "YoutubeUrl"
    attribute :thumb_url, "ThumbUrl"
  end

  # An animal, as the animals feed and the animal endpoint describe one.
  class Animal < Record
    TYPES = ["Dog", "Cat", "Bird", "Rabbit", "Equine", "Barnyard", "Small Mammal", "Large Mammal",
             "Exotic/Other"].freeze

    attribute :internal_id, "Internal-ID"
    attribute :id, "ID"
    attribute :name, "Name"
    attribute :litter_group_id, "LitterGroupId"
    attribute :type, "Type"
    attribute :current_location, "CurrentLocation"
    attribute :campus, "Campus"
    attribute :sex, "Sex"
    attribute :status, "Status"
    flag :in_foster, "InFoster"
    attribute :associated_people, "AssociatedPerson", as: [AssociatedPerson]
    attribute :current_weight_pounds, "CurrentWeightPounds"
    attribute :size, "Size"
    attribute :altered, "Altered"
    attribute :born_at, "DOBUnixTime", as: :time
    attribute :age_months, "Age"
    attribute :cover_photo, "CoverPhoto"
    attribute :photos, "Photos"
    attribute :videos, "Videos", as: [Video]
    attribute :breed, "Breed"
    attribute :color, "Color"
    attribute :pattern, "Pattern"
    attribute :adoption_fee_groups, "AdoptionFeeGroup", as: [AdoptionFeeGroup]
    attribute :description, "Description"
    attribute :previous_ids, "PreviousIds", as: [PreviousId]
    attribute :microchips, "Microchips", as: [Microchip]
    attribute :last_intake_at, "LastIntakeUnixTime", as: :time
    attribute :attributes, "Attributes", as: [Attribute]
    attribute :last_updated_at, "LastUpdatedUnixTime", as: :time

    # The names of the animal's attributes.
    def attribute_names = attributes.map(&:name).compact

    # Whether the animal is spayed or neutered: true, false, or nil for "Unknown".
    def altered?
      case altered.to_s.downcase
      when "yes" then true
      when "no" then false
      end
    end
  end
end
