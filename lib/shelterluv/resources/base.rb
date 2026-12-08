# frozen_string_literal: true

module Shelterluv
  module Resources
    # What every feed shares: one page or every record, one record by id,
    # and a plain word about the key's scope when Shelterluv refuses.
    class Base
      # The most records Shelterluv puts on a page, and what `each` asks for.
      MAX_LIMIT = 100

      def initialize(client)
        @client = client
      end

      protected

      attr_reader :client

      def http = client.http

      # One page of `path`. `key` is the name the records are listed under
      # in the envelope ("people"). `offset` and `limit` ride in `params`.
      # The page after this one starts where its limit ends, or, when no
      # limit was asked for, after as many records as it holds.
      def page_of(path, params, key:, record:)
        offset = Integer(params.fetch(:offset, 0))
        limit = params[:limit] && Integer(params[:limit])
        body = scoped { http.get(path, params) }
        page = Page.from(body, key: key, record: record, offset: offset, limit: limit) do
          page_of(path, params.merge(offset: offset + (limit || page.size)), key: key, record: record)
        end
      end

      # Every record of `path`, page after page, lazily. Without a block,
      # an Enumerator.
      def each_of(path, params, key:, record:, &block)
        return to_enum(:each_of, path, params, key: key, record: record) unless block_given?

        params = { offset: 0 }.merge(params, limit: MAX_LIMIT)
        page = page_of(path, params, key: key, record: record)
        loop do
          page.each(&block)
          break if page.empty? || !page.has_more?

          page = page.next_page
        end
      end

      # One record. Shelterluv answers an id it doesn't know with a 200
      # that says `"success": 0`; that is a failure, not an empty record.
      def one(path, record:)
        body = scoped { http.get(path) }
        raise APIError.new(status: 200, body: body) unless Page.success?(body)

        record.new(body)
      end

      # Shelterluv answers a feed outside the key's scope with an empty 403
      # that says nothing about why; this says it.
      def scoped
        yield
      rescue AuthorizationError => e
        raise AuthorizationError.new(status: e.status, body: e.body, headers: e.headers, message: scope_hint)
      end

      def scope_hint
        "the API key has no #{self.class::SCOPE.capitalize} scope. Grant it in Shelterluv under Configuration, " \
          "Integrations, API Keys."
      end

      # A path from literal segments and ids. An id with anything unusual
      # in it is percent-encoded; a blank one is refused, since the path
      # without it would name the whole feed.
      def path(*parts)
        parts.map do |part|
          text = part.to_s
          raise ArgumentError, "a blank id can't go in a path (#{parts.inspect})" if text.strip.empty?

          text.match?(LITERAL) ? text : percent_encode(text)
        end.join("/")
      end

      # Every byte outside the unreserved set, as %XX.
      def percent_encode(text)
        text.b.gsub(UNSAFE) { |byte| format("%%%02X", byte.ord) }
      end

      LITERAL = %r{\A[A-Za-z0-9_./-]+\z}
      UNSAFE = /[^A-Za-z0-9_.~-]/
    end
  end
end
