# frozen_string_literal: true

require "test_helper"

module Shelterluv
  class RecordTest < Minitest::Test
    def test_fields_are_reachable_by_api_name_and_by_ruby_reader
      person = Person.new("Internal-ID" => "1503822", "ID" => "381", "Firstname" => "Pat", "Lastname" => "Adopter",
                          "Email" => "pat@example.com", "Something" => "new")

      assert_equal "1503822", person.internal_id
      assert_equal "381", person.id
      assert_equal "Pat Adopter", person.name
      assert_equal "pat@example.com", person["Email"]
      assert_equal "new", person[:Something]
      assert_nil person.phone
    end

    def test_symbol_keys_are_accepted
      assert_equal({ "Firstname" => "Pat" }, Person.new(Firstname: "Pat").to_h)
    end

    def test_unix_timestamps_become_utc_times_whether_numbers_or_strings
      animal = Animal.new("DOBUnixTime" => 1_672_531_199, "LastIntakeUnixTime" => "1672531199",
                          "LastUpdatedUnixTime" => "soon")

      assert_equal Time.utc(2022, 12, 31, 23, 59, 59), animal.born_at
      assert_equal Time.utc(2022, 12, 31, 23, 59, 59), animal.last_intake_at
      assert_equal "soon", animal.last_updated_at
      assert_nil Animal.new({}).born_at
    end

    def test_flags_read_every_spelling
      assert_predicate Animal.new("InFoster" => true), :in_foster?
      assert_predicate Attribute.new("Publish" => "Yes"), :publish?
      refute_predicate Attribute.new("Publish" => "No"), :publish?
      assert_nil Animal.new({}).in_foster?
    end

    def test_altered_reads_yes_no_and_unknown
      assert_predicate Animal.new("Altered" => "Yes"), :altered?
      refute_predicate Animal.new("Altered" => "No"), :altered?
      assert_nil Animal.new("Altered" => "Unknown").altered?
    end

    def test_nested_objects_become_records_even_when_doubly_listed
      animal = Animal.new("Attributes" => [{ "Internal-ID" => "20182", "AttributeName" => "Foster-to-Adopt",
                                             "Publish" => "Yes" }],
                          "Videos" => [[{ "VideoId" => "dQw4w9WgXcQ" }]],
                          "AssociatedPerson" => [{ "FirstName" => "Sam", "OutDateUnixTime" => 1_672_531_199,
                                                   "RelationshipType" => "foster" }])

      assert_equal ["Foster-to-Adopt"], animal.attribute_names
      assert_equal "20182", animal.attributes.first.internal_id
      assert_equal ["dQw4w9WgXcQ"], animal.videos.map(&:video_id)
      assert_equal "foster", animal.associated_people.first.relationship_type
      assert_equal Time.utc(2022, 12, 31, 23, 59, 59), animal.associated_people.first.out_at
      assert_empty Animal.new({}).microchips
    end

    def test_a_person_knows_their_adoptions_and_attributes
      person = Person.new("Animal_ids" => [123, "456"], "Attributes" => [{ "AttributeName" => "Volunteer" }])

      assert_equal %w[123 456], person.adopted_animal_ids
      assert_predicate person, :adopter?
      refute_predicate Person.new({}), :adopter?
      assert_equal ["Volunteer"], person.attribute_names
    end

    def test_an_event_sorts_its_associated_records
      event = Event.new("Type" => "Outcome.Adoption", "Time" => 1_672_531_199,
                        "AssociatedRecords" => [{ "Type" => "Animal", "Id" => "1481482" },
                                                { "Type" => "Person", "Id" => "1503822" },
                                                { "Type" => "Partner", "Id" => "372321" }],
                        "Jurisdiction" => { "Id" => 42, "Name" => "City of Austin" })

      assert_predicate event, :adoption?
      assert_equal Time.utc(2022, 12, 31, 23, 59, 59), event.time
      assert_equal ["1481482"], event.animal_ids
      assert_equal ["1503822"], event.person_ids
      assert_equal ["372321"], event.partner_ids
      assert_equal "City of Austin", event.jurisdiction.name
    end

    def test_the_event_types_are_listed
      assert_includes Event::TYPES, "Intake.Stray"
      assert_includes Event::TYPES, "Outcome.Adoption"
    end

    def test_vaccines_and_partners_use_snake_case_fields
      vaccine = Vaccine.new("id" => 382, "completed_at" => "1672531199", "scheduled_for" => "")
      partner = Partner.new("name" => "AWL", "internal_id" => 378_453,
                            "contacts" => [[{ "name" => "John Doe", "email" => "j@example.com" }]])

      assert_equal 382, vaccine.id
      assert_predicate vaccine, :completed?
      assert_nil vaccine.scheduled_for
      refute_predicate Vaccine.new({}), :completed?
      assert_equal ["John Doe"], partner.contacts.map(&:name)
      assert_equal "#<Shelterluv::Partner name=\"AWL\" internal_id=378453 contacts=[[{\"name\" => \"John Doe\", " \
                   "\"email\" => \"j@example.com\"}]]>", partner.inspect
    end

    def test_records_compare_by_class_and_content
      assert_equal Person.new("ID" => "1"), Person.new(ID: "1")
      refute_equal Person.new("ID" => "1"), Animal.new("ID" => "1")
    end
  end
end
