const { isDeepStrictEqual } = require("node:util");

// Use map with an arrow callback that takes a task and its index.
// Return a new array of labels starting at 1, such as "1. Read".
const numberTasks = tasks => { 
  let count = 1
  return tasks.map( task => count++ + ". "+ task)
};


const cases = [
  { tasks: ["Read", "Write", "Review"], expected: ["1. Read", "2. Write", "3. Review"] },
  { tasks: ["Walk"], expected: ["1. Walk"] },
  { tasks: ["Run", "Run"], expected: ["1. Run", "2. Run"] },
  { tasks: [], expected: [] },
];

for (const { tasks, expected } of cases) {
  const actual = numberTasks(tasks);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { tasks, expected, actual });
  if (!passed) process.exitCode = 1;
}
