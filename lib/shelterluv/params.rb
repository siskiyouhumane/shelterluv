# frozen_string_literal: true

require "date"

module Shelterluv
  # Turns Ruby values into what the API's query string expects: nils are
  # dropped and times become Unix timestamps, which is how `since` and
  # `from` are given.
  module Params
    module_function

    def query(params)
      params.to_h.filter_map do |key, value|
        value = encode(value)
        [key.to_s, value] unless value.nil?
      end.to_h
    end

    def encode(value)
      case value
      when nil then nil
      when Time, DateTime then value.to_i
      when Date then value.to_time.to_i
      when true, false then value.to_s
      else value
      end
    end
  end
end
