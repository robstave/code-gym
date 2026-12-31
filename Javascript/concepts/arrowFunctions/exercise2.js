const { isDeepStrictEqual } = require("node:util");

// Return an array of names in the original order.
// A student passes when their score is at least the cutoff.
// Use arrow callbacks with filter and map.
const passingNames = (students, cutoff) => {
  return students.filter(student => student.score >= cutoff).map(student => student.name)
};

const students = [
  { name: "Maya", score: 70 },
  { name: "Sam", score: 55 },
  { name: "Lee", score: 90 },
];

const cases = [
  { students, cutoff: 70, expected: ["Maya", "Lee"] },
  { students, cutoff: 90, expected: ["Lee"] },
  { students, cutoff: 95, expected: [] },
  { students: [], cutoff: 70, expected: [] },
];

for (const { students, cutoff, expected } of cases) {
  const actual = passingNames(students, cutoff);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { students, cutoff, expected, actual });
  if (!passed) process.exitCode = 1;
}
