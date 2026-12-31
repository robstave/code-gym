const { isDeepStrictEqual } = require("node:util");

class Shelf {
  constructor(books) {
    this.books = books;
  }

  *[Symbol.iterator]() {
    yield* this.books;
  }
}

const shelf = new Shelf([
  { title: "Sky", pages: 90 },
  { title: "Ocean", pages: 200 },
  { title: "Forest", pages: 320 },
]);

// Use for...of directly on the shelf. Return the title of the first book
// with at least minPages pages. Stop searching as soon as you find one.
// Return null if no book qualifies.
const firstLongBook = (shelf, minPages) => {
};

const cases = [
  { shelf, minPages: 200, expected: "Ocean" },
  { shelf, minPages: 300, expected: "Forest" },
  { shelf, minPages: 500, expected: null },
  { shelf: new Shelf([]), minPages: 1, expected: null },
];

for (const { shelf, minPages, expected } of cases) {
  const actual = firstLongBook(shelf, minPages);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { shelf, minPages, expected, actual });
  if (!passed) process.exitCode = 1;
}
