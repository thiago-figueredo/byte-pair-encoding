type CodePointMapEntry = {
  count: number;
  indexes: number[];
  replaceCodePoint: number | null;
};

export class BytePair {
  private static unicodeVocabulary = BytePair.generateUnicodeVocabulary();
  private codePointMap = new Map<string, CodePointMapEntry>();
  private codePoints: number[] = [];
  private maxCodePoint?: number;
  private defaultMapEntry: CodePointMapEntry = {
    count: 0,
    indexes: [],
    replaceCodePoint: null,
  };

  encode(text: string): number[] {
    this.codePointMap.clear();

    this.codePoints = this.getCodePoints(text);

    for (let i = 0; i < this.codePoints.length - 1; ++i) {
      const bytePair = text.charAt(i).concat(text.charAt(i + 1));

      if (bytePair.length !== 2) continue;

      const entry = this.codePointMap.get(bytePair) ?? this.defaultMapEntry;
      const newIndexes = [...(entry.indexes ?? []), i];

      this.codePointMap.set(bytePair, {
        count: entry.count + 1,
        indexes: newIndexes,
        replaceCodePoint: null,
      });
    }

    if (this.codePointMap.values().every((entry) => entry.count <= 1)) {
      return this.codePoints;
    }

    const mostRepeatedBytePair = this.codePointMap
      .values()
      .reduce((mostRepeated, current) => {
        return current.count > mostRepeated.count ? current : mostRepeated;
      }, this.defaultMapEntry);

    this.replaceBytePairsAt(text, mostRepeatedBytePair.indexes);

    const encodedText = this.codePoints
      .filter((c) => c >= 0)
      .map((c) => String.fromCodePoint(c))
      .join("");

    return this.encode(encodedText);
  }

  private getCodePoints(text: string): number[] {
    const codePoints: number[] = [];

    for (let c of text) {
      codePoints.push(this.getCodePoint(c));
    }

    return codePoints;
  }

  private getCodePoint(c: string): number {
    const codePoint = c.codePointAt(0);

    if (codePoint === undefined) {
      throw new Error(`Could not get code point for ${c}`);
    }

    return codePoint;
  }

  private static generateUnicodeVocabulary(): number[] {
    const vocabulary: number[] = [];
    const maxCodePoint = 0x10ffff;

    for (let codePoint = 0; codePoint <= maxCodePoint; codePoint++) {
      vocabulary.push(codePoint);
    }

    return vocabulary;
  }

  private nextAvailableCodePoint(index: number): number {
    this.maxCodePoint ??= Math.max(...this.codePoints);

    const maxCodePointIndex = BytePair.unicodeVocabulary.indexOf(
      this.maxCodePoint
    );

    const nextCodePointIndex =
      (maxCodePointIndex + 1) % BytePair.unicodeVocabulary.length;

    const nextCodePoint = BytePair.unicodeVocabulary[nextCodePointIndex];

    if (nextCodePoint === undefined) {
      throw new Error(`Could not get next code point`);
    }

    this.maxCodePoint = nextCodePoint;

    return nextCodePoint;
  }

  private replaceBytePairsAt(text: string, indexes: number[]): void {
    indexes.forEach((index) => {
      const bytePair = text.charAt(index).concat(text.charAt(index + 1));

      let entry = this.codePointMap.get(bytePair) ?? {
        count: 0,
        indexes: [],
        replaceCodePoint: null,
      };

      if (entry.replaceCodePoint === null) {
        entry.replaceCodePoint = this.nextAvailableCodePoint(index);
      }

      this.codePointMap.set(bytePair, entry);

      this.codePoints[index] = entry.replaceCodePoint;
      this.codePoints[index + 1] = -1;
    });
  }
}
