const { isDeepStrictEqual } = require("node:util");

class Shelf {
  constructor(books) {
    this.books = books;
  }

  *[Symbol.iterator]() {
    yield* this.books;
  }
}

// Each book is a title string. Use for...of directly on shelf.
// Return a new array of titles in shelf order. An empty shelf gives [].
const listTitles = (shelf) => {
};

const cases = [
  { shelf: new Shelf(["Sky", "Ocean"]), expected: ["Sky", "Ocean"] },
  { shelf: new Shelf(["Forest"]), expected: ["Forest"] },
  { shelf: new Shelf([]), expected: [] },
];

for (const { shelf, expected } of cases) {
  const actual = listTitles(shelf);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { shelf, expected, actual });
  if (!passed) process.exitCode = 1;
}
