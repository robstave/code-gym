const books = [
  { title: "Dune", copies: 2 },
  { title: "The Hobbit", copies: 0 },
  { title: "Frankenstein", copies: 1 },
];

// Keep books that have at least one copy available.
const available = books.filter(book => book.copies > 0);

// The parentheses around the object make it an implicit return.
const labels = available.map(book => ({
  title: book.title,
  lastCopy: book.copies === 1,
}));

console.log(labels);
// [
//   { title: 'Dune', lastCopy: false },
//   { title: 'Frankenstein', lastCopy: true }
// ]
