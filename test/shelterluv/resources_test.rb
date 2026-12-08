# frozen_string_literal: true

require "test_helper"

module Shelterluv
  # Every feed: the paths and parameters sent, and the records answered.
  class ResourcesTest < Minitest::Test
    PEOPLE = "api/v1/people"

    def test_list_asks_for_one_page_with_the_bearer_token_and_the_given_window
      stub_feed(PEOPLE, "people", [record(1)], query: { limit: 10, offset: 20 })

      page = client.people.list(limit: 10, offset: 20)

      assert_requested :get, "#{BASE}/#{PEOPLE}", query: { "limit" => "10", "offset" => "20" },
                                                  headers: { "Authorization" => "Bearer sl-key" }
      assert_instance_of Page, page
      assert_equal ["1"], page.map(&:internal_id)
      assert_equal 20, page.offset
    end

    def test_the_next_page_of_a_list_starts_where_its_limit_ends
      stub_feed(PEOPLE, "people", [record(1)], query: { limit: 10, offset: 20 }, has_more: true)
      following = stub_feed(PEOPLE, "people", [record(2)], query: { limit: 10, offset: 30 })

      page = client.people.list(limit: 10, offset: 20).next_page

      assert_requested following
      assert_equal 30, page.offset
    end

    def test_the_next_page_of_a_list_without_a_limit_starts_after_the_records_it_holds
      stub_feed(PEOPLE, "people", [record(1), record(2)], query: { offset: 0 }, has_more: true)
      following = stub_feed(PEOPLE, "people", [record(3)], query: { offset: 2 })

      client.people.list(offset: 0).next_page

      assert_requested following
    end

    def test_each_follows_has_more_across_pages_by_offset_and_is_lazy
      first = stub_feed(PEOPLE, "people", [record(1), record(2)], query: { offset: 0, limit: 100 }, has_more: true)
      second = stub_feed(PEOPLE, "people", [record(3)], query: { offset: 100, limit: 100 })
      enumerator = client.people.each

      assert_not_requested :get, "#{BASE}/#{PEOPLE}", query: hash_including({})
      assert_equal %w[1 2 3], enumerator.map(&:internal_id)
      assert_requested first
      assert_requested second
    end

    def test_each_stops_on_an_empty_page_even_if_has_more_is_set
      stub_feed(PEOPLE, "people", [], has_more: true)

      assert_empty client.people.each.to_a
      assert_requested :get, "#{BASE}/#{PEOPLE}", query: hash_including({}), times: 1
    end

    def test_a_bare_array_is_paged_while_pages_are_full
      full_page = Array.new(100) { |index| record(index + 1) }
      stub_request(:get, "#{BASE}/#{PEOPLE}").with(query: hash_including("offset" => "0"))
                                             .to_return(json_response(full_page))
      stub_request(:get, "#{BASE}/#{PEOPLE}").with(query: hash_including("offset" => "100"))
                                             .to_return(json_response([record(101)]))

      assert_equal 101, client.people.each.count
    end

    def test_people_filters_are_passed_through_with_times_as_unix_timestamps
      since = Time.utc(2024, 11, 12, 12)
      stub_feed(PEOPLE, "people", [], query: { type: "adopter", from: since.to_i })

      client.people.list(type: "adopter", from: since)

      assert_requested :get, "#{BASE}/#{PEOPLE}", query: { "type" => "adopter", "from" => since.to_i.to_s }
    end

    def test_a_person_is_found_by_internal_id
      stub_request(:get, "#{BASE}/#{PEOPLE}/1503822").to_return(json_response(record(1_503_822)))

      assert_equal "1503822", client.people.find(1_503_822).internal_id
    end

    def test_a_failure_reported_inside_a_200_on_find_raises
      stub_request(:get, "#{BASE}/#{PEOPLE}/99").to_return(json_response({ "success" => 0, "error_message" => "Nope" }))

      error = assert_raises(APIError) { client.people.find(99) }

      assert_equal 200, error.status
      assert_match(/Nope/, error.message)
    end

    def test_an_unusual_id_is_percent_encoded_in_the_path
      stub_request(:get, "#{BASE}/#{PEOPLE}/a%20b%3F").to_return(json_response(record("a b?")))

      assert_equal "a b?", client.people.find("a b?").internal_id
    end

    def test_a_blank_id_is_refused_rather_than_sent
      assert_raises(ArgumentError) { client.people.find("") }
      assert_raises(ArgumentError) { client.animals.events(nil).list }
    end

    def test_a_missing_record_raises_not_found
      stub_request(:get, "#{BASE}/api/v1/animals/9").to_return(json_response({}, status: 404))

      assert_raises(NotFoundError) { client.animals.find(9) }
    end

    def test_a_403_names_the_missing_scope_for_the_feed
      stub_request(:get, "#{BASE}/#{PEOPLE}").with(query: hash_including({})).to_return(json_response([], status: 403))
      stub_request(:get, "#{BASE}/api/v1/animals/7/vaccines").with(query: hash_including({}))
                                                             .to_return(json_response([], status: 403))

      people = assert_raises(AuthorizationError) { client.people.list }
      vaccines = assert_raises(AuthorizationError) { client.animals.vaccines(7).list }

      assert_equal "Shelterluv responded with HTTP 403: the API key has no People scope. Grant it in Shelterluv " \
                   "under Configuration, Integrations, API Keys.", people.message
      assert_includes vaccines.message, "no Vaccines scope"
      assert_equal 403, people.status
    end

    def test_a_401_is_an_authentication_error_with_shelterluvs_message
      stub_request(:get, "#{BASE}/#{PEOPLE}").with(query: hash_including({}))
                                             .to_return(json_response({ "success" => 0,
                                                                        "error_message" => "Invalid API key" },
                                                                      status: 401))

      error = assert_raises(AuthenticationError) { client.people.each.to_a }

      assert_includes error.message, "HTTP 401: Invalid API key"
    end

    def test_a_failure_reported_in_a_200_body_raises
      stub_request(:get, "#{BASE}/#{PEOPLE}").with(query: hash_including({}))
                                             .to_return(json_response({ "success" => 0,
                                                                        "error_message" => "Invalid API key" }))

      error = assert_raises(APIError) { client.people.list }

      assert_includes error.message, "Invalid API key"
    end

    def test_animals_are_listed_filtered_and_found
      stub_feed("api/v1/animals", "animals", [{ "Internal-ID" => "1", "Name" => "Camelia" }],
                query: { status_type: "in custody", since: 1_672_531_199, sort: "updated_at" })
      stub_request(:get, "#{BASE}/api/v1/animals/1").to_return(json_response({ "Internal-ID" => "1" }))

      animals = client.animals.list(status_type: "in custody", since: 1_672_531_199, sort: "updated_at")

      assert_equal ["Camelia"], animals.map(&:name)
      assert_equal "1", client.animals.find(1).internal_id
    end

    def test_an_animals_events_and_vaccines_are_scoped_to_it
      stub_feed("api/v1/animals/1/events", "events", [{ "Type" => "Outcome.Adoption" }], query: { since: 5 })
      stub_feed("api/v1/animals/1/vaccines", "vaccines", [{ "id" => 382 }], query: { status: "overdue" })

      assert_equal ["Outcome.Adoption"], client.animals.events(1).list(since: 5).map(&:type)
      assert_equal [382], client.animals.vaccines(1).each(status: "overdue").map(&:id)
    end

    def test_events_come_from_the_reporting_feed_or_the_full_one
      stub_feed("api/v1/events", "events", [{ "Type" => "Intake.Stray" }], query: { since: 7 })
      stub_feed("api/v1/events/all", "events", [{ "Type" => "Intake.Service" }])

      assert_equal ["Intake.Stray"], client.events.list(since: 7).map(&:type)
      assert_equal ["Intake.Service"], client.events.each(all: true).map(&:type)
    end

    def test_vaccines_are_listed_by_status
      stub_feed("api/v1/vaccines", "vaccines", [{ "id" => 1 }], query: { status: "scheduled" })

      assert_equal [1], client.vaccines.list(status: "scheduled").map(&:id)
    end

    def test_a_partner_is_found_on_the_v3_endpoint
      stub_request(:get, "#{BASE}/api/v3/partners/372321")
        .to_return(json_response({ "name" => "AWL", "internal_id" => 372_321 }))

      assert_equal "AWL", client.partners.find(372_321).name
    end

    def test_raw_requests_and_a_custom_base_url
      stub_request(:get, "https://sl.example.test/api/v1/people").with(query: hash_including({}))
                                                                 .to_return(json_response(envelope("people", [])))
      stub_request(:get, "#{BASE}/api/v1/new-thing").with(query: { "a" => "1" }).to_return(json_response({ "x" => 1 }))

      Client.new(api_key: "k", base_url: "https://sl.example.test").people.list

      assert_requested :get, "https://sl.example.test/api/v1/people", query: hash_including({})
      assert_equal({ "x" => 1 }, client.get("api/v1/new-thing", a: 1))
    end

    private

    def record(number)
      { "Internal-ID" => number.to_s, "Firstname" => "Pat", "Lastname" => "Adopter",
        "Email" => "adopter#{number}@example.com" }
    end
  end
end
