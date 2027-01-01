const { isDeepStrictEqual } = require("node:util");

// Use for...of with seats.entries() to get each index and seat object.
// Return the first available seat's number, starting at 1. Return -1 if none are open.
const firstOpenSeat = (seats) => {
  for (let [index, seat] of seats.entries()) {
    if (seat.open) {
      return index + 1;
    }
  }
  return -1;
};

const cases = [
  {
    seats: [{ open: false }, { open: true }, { open: true }],
    expected: 2,
  },
  { seats: [{ open: true }], expected: 1 },
  { seats: [{ open: false }, { open: false }], expected: -1 },
  { seats: [], expected: -1 },
];

for (const { seats, expected } of cases) {
  const actual = firstOpenSeat(seats);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { seats, expected, actual });
  if (!passed) process.exitCode = 1;
}
