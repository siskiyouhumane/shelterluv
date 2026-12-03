# frozen_string_literal: true

module Shelterluv
  # A contact at a partner organization.
  class PartnerContact < Record
    attribute :name
    attribute :email
    attribute :phone
    attribute :internal_id
  end

  # A partner organization.
  class Partner < Record
    attribute :name
    attribute :internal_id
    attribute :contacts, as: [PartnerContact]
  end
end
