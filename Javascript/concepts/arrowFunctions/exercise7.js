const { isDeepStrictEqual } = require("node:util");

// Use arrow callbacks with sort and map to return player names by score.
// Put the highest score first. Keep tied players in their original order.
// Leave the input array unchanged.
const rankPlayers = players => {

  // note ... for shallow copy
  return [...players].sort((a,b) => { return b.score - a.score}).map(player => player.name)
};

const cases = [
  {
    players: [{ name: "Kai", score: 2 }, { name: "Mia", score: 10 }, { name: "Ben", score: 5 }],
    expected: ["Mia", "Ben", "Kai"],
  },
  {
    players: [{ name: "Zoe", score: 8 }, { name: "Ali", score: 8 }],
    expected: ["Zoe", "Ali"],
  },
  { players: [{ name: "Sam", score: 0 }], expected: ["Sam"] },
  { players: [], expected: [] },
  {
    players: [
      { name: "Kai", score: 2 },
      { name: "Mia", score: 10 },
      { name: "Ben", score: 5 },
      { name: "Zoe", score: 20 },
      { name: "Ali", score: 9 },
    ],
    expected: ["Zoe", "Mia", "Ali", "Ben", "Kai"],
  },
  {
    players: [
      { name: "Zoe", score: 8 },
      { name: "Kai", score: 3 },
      { name: "Ali", score: 8 },
      { name: "Mia", score: 5 },
      { name: "Ben", score: 3 },
    ],
    expected: ["Zoe", "Ali", "Mia", "Kai", "Ben"],
  },
  {
    players: [
      { name: "Sam", score: 0 },
      { name: "Ben", score: 0 },
      { name: "Mia", score: 0 },
      { name: "Kai", score: 0 },
      { name: "Ali", score: 0 },
    ],
    expected: ["Sam", "Ben", "Mia", "Kai", "Ali"],
  },
  {
    players: [
      { name: "Ben", score: 1 },
      { name: "Kai", score: 2 },
      { name: "Mia", score: 3 },
      { name: "Sam", score: 4 },
      { name: "Zoe", score: 5 },
    ],
    expected: ["Zoe", "Sam", "Mia", "Kai", "Ben"],
  },
];

for (const { players, expected } of cases) {
  const original = structuredClone(players);
  const actual = rankPlayers(players);
  const unchanged = isDeepStrictEqual(players, original);
  const passed = isDeepStrictEqual(actual, expected) && unchanged;
  console.log(passed ? "PASS" : "FAIL", { players, expected, actual, unchanged });
  if (!passed) process.exitCode = 1;
}
