import { describe, expect, it } from "bun:test";
import { BytePair } from "../src/byte-pair-encoding";

describe("BytePair", () => {
  describe("encode", () => {
    it("should return an empty array when encoding an empty string", () => {
      expect(new BytePair().encode("")).toEqual([]);
    });

    it("should not replace byte pair when text has no byte pair repeated", () => {
      const text = "abcdefghijklmnopqrstuvwxyz";
      const result = new BytePair().encode(text);
      const expected = text.split("").map((c) => c.charCodeAt(0));

      expect(result).toEqual(expected);
    });

    it("should replace one byte pair repeated", () => {
      const text = "aabbaaccddee";
      const result = new BytePair().encode(text);

      const expected = "fbbfccddee".split("").map((c) => c.charCodeAt(0));

      expect(result).toEqual(expected);
    });

    it("should replace multiple byte pair repeated", () => {
      const text = "aabbaaccbbee"; // aa -> f, bb -> g
      const result = new BytePair().encode(text);
      const expected = "fgfccgee".split("").map((c) => c.charCodeAt(0));

      expect(result).toEqual(expected);
    });
  });

  it("should recursively replace byte pairs", () => {
    const text = "aaabdaaabac"; // -> eabdeabac -> fbdfbac -> gdgac
    const result = new BytePair().encode(text);
    const expected = "gdgac".split("").map((c) => c.charCodeAt(0));

    expect(result).toEqual(expected);
  });
});
