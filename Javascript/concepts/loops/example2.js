const cases = [
  { players: ["Kai", "Mia"], expected: 2 },
  { players: [], expected: 0 },
];

// Each pass unpacks one test case into two local variables.
for (const { players, expected } of cases) {
  const actual = players.length;
  console.log(actual === expected ? "PASS" : "FAIL", { players, expected, actual });
}

// entries() adds the index to each case. The index starts at zero.
for (const [index, { players, expected }] of cases.entries()) {
  console.log("Case", index + 1, players.length === expected ? "PASS" : "FAIL");
}
// Case 1 PASS
// Case 2 PASS

// Here we have one object, so we ask for its key-value pairs.
const scores = { Kai: 2, Mia: 10 };
for (const [name, score] of Object.entries(scores)) {
  console.log(name, score);
}
// Kai 2
// Mia 10
