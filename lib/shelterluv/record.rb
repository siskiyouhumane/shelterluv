# frozen_string_literal: true

module Shelterluv
  # One record as the API sent it. Every field is reachable by its API name
  # through `[]` ("Internal-ID", "Firstname"), and the documented ones have
  # Ruby readers too: `person.internal_id`, `person.first_name`. Readers
  # for Unix timestamps answer a Time, readers for flags true or false, and
  # readers for nested objects their own records. A field Shelterluv leaves
  # out reads as nil.
  class Record
    TRUE_VALUES = [true, 1, "1", "true", "yes", "y"].freeze

    class << self
      def attributes = @attributes ||= {}

      def inherited(subclass)
        super
        subclass.instance_variable_set(:@attributes, attributes.dup)
      end

      # Declares a reader `name` for the API field `key` (the name itself,
      # when the API spells it the same). `as:` casts the raw value: :time
      # for a Unix timestamp, :boolean, a Record class for a nested object,
      # or [Class] for a list of them.
      def attribute(name, key = name.to_s, as: nil)
        attributes[name] = key
        define_method(name) { cast(self[key], as) }
      end

      # Readers named after a flag get a `?` form too.
      def flag(name, key = name.to_s)
        attribute(name, key, as: :boolean)
        alias_method :"#{name}?", name
      end
    end

    def initialize(attributes = {})
      @attributes = (attributes || {}).to_h.transform_keys(&:to_s)
    end

    def [](key) = @attributes[key.to_s]
    def key?(key) = @attributes.key?(key.to_s)
    def to_h = @attributes.dup

    def ==(other) = other.class == self.class && other.to_h == @attributes
    alias eql? ==
    def hash = [self.class, @attributes].hash

    def inspect
      shown = self.class.attributes.first(3).map { |name, key| "#{name}=#{self[key].inspect}" }
      "#<#{self.class.name} #{shown.join(' ')}>"
    end

    private

    def cast(value, as)
      case as
      when nil then value
      when :time then cast_time(value)
      when :boolean then cast_boolean(value)
      when Array then Array(value).flatten.grep(Hash).map { |item| as.first.new(item) }
      else value.is_a?(Hash) ? as.new(value) : nil
      end
    end

    # Shelterluv writes times as Unix timestamps, sometimes as strings of
    # digits. Anything else is handed back as it came rather than lost.
    def cast_time(value)
      return value if value.nil? || value.is_a?(Time)

      text = value.to_s.strip
      return nil if text.empty?

      text.match?(/\A-?\d+(\.\d+)?\z/) ? Time.at(text.to_r).utc : value
    end

    def cast_boolean(value)
      return nil if value.nil?

      TRUE_VALUES.include?(value.is_a?(String) ? value.strip.downcase : value)
    end
  end
end
