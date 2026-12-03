# frozen_string_literal: true

require "test_helper"

module Shelterluv
  class PageTest < Minitest::Test
    def test_a_page_from_the_envelope_knows_its_records_total_and_whether_more_follow
      page = Page.from(envelope("people", [{ "ID" => "1" }, { "ID" => "2" }], has_more: true, total: 5),
                       key: "people", record: Person) { :next }

      assert_equal %w[1 2], page.map(&:id)
      assert_equal 5, page.total_count
      assert_predicate page, :has_more?
      assert_predicate page, :next_page?
      assert_equal :next, page.next_page
    end

    def test_the_last_page_has_no_next
      page = Page.from(envelope("people", [{ "ID" => "1" }]), key: "people", record: Person) { flunk "fetched" }

      refute_predicate page, :has_more?
      assert_nil page.next_page
    end

    def test_has_more_is_read_from_every_spelling
      assert_predicate Page.from(envelope("people", []).merge("has_more" => "1"), key: "people", record: Person),
                       :has_more?
      refute_predicate Page.from(envelope("people", []).merge("has_more" => "0"), key: "people", record: Person),
                       :has_more?
    end

    def test_a_bare_list_is_full_when_it_reaches_the_limit
      full = Page.from([{ "ID" => "1" }, { "ID" => "2" }], key: "people", record: Person, limit: 2)
      short = Page.from([{ "ID" => "1" }], key: "people", record: Person, limit: 2)

      assert_predicate full, :has_more?
      refute_predicate short, :has_more?
      refute_predicate Page.from([{ "ID" => "1" }], key: "people", record: Person), :has_more?
      assert_nil full.total_count
    end

    def test_a_failure_reported_inside_a_200_raises
      error = assert_raises(APIError) do
        Page.from({ "success" => 0, "error_message" => "Invalid API key" }, key: "people", record: Person)
      end

      assert_equal 200, error.status
      assert_includes error.message, "Invalid API key"
      assert_raises(APIError) { Page.from("<html>", key: "people", record: Person) }
    end
  end
end
