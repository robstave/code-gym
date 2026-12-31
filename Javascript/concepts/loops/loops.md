# JavaScript loops

| What you need | Loop to use |
| --- | --- |
| Each value in an array, string, or set | `for (const value of items)` |
| An index for comparing neighbors or walking backward | `for (let i = 0; i < items.length; i++)` |
| An index and its value together | `for (const [i, value] of items.entries())` |
| Fields from each object in an array | `for (const { name, score } of players)` |
| Keys and values from one plain object | `for (const [key, value] of Object.entries(obj))` |
| Repeat while a condition holds | `while (condition)` |
| Run at least once, then check the condition | `do { ... } while (condition)` |

## Looping over test cases

The arrow function exercises store each test case as an object. The array holds several of those objects. On each pass, `for...of` gives you one object.

```js
const cases = [
  { players: ["Kai", "Mia"], expected: 2 },
  { players: [], expected: 0 },
];

for (const testCase of cases) {
  const players = testCase.players;
  const expected = testCase.expected;
  console.log(players.length === expected); // true, true
}
```

You can pull the properties into local variables in the loop header. This is **object destructuring**. On the first pass, `players` is `["Kai", "Mia"]` and `expected` is `2`.

```js
for (const { players, expected } of cases) {
  const actual = players.length;
  console.log(actual === expected ? "PASS" : "FAIL", { actual, expected });
}
```

To number the tests, use `cases.entries()`. It gives you a pair like `[0, { players: ["Kai", "Mia"], expected: 2 }]`. The square brackets unpack the pair and the braces unpack the object inside it.

```js
for (const [index, { players, expected }] of cases.entries()) {
  console.log(index + 1, players.length, expected);
}
// 1 2 2
// 2 0 0
```

## Looping over one object

A plain object needs a way to produce a list of properties. Use `Object.keys()` for names, `Object.values()` for values, or `Object.entries()` for both. These methods include the object's own enumerable string keys.

```js
const scores = { Kai: 2, Mia: 10 };

for (const [name, score] of Object.entries(scores)) {
  console.log(name, score);
}
// Kai 2
// Mia 10
```

`for...in` visits enumerable property names, including inherited ones. For arrays, use `for...of` to get the values. A `Map` already yields key-value pairs, so you can write `for (const [key, value] of myMap)` directly.

## Index loops and early exits

The three parts of a `for` loop set the starting point, check whether to continue, and update the index after each pass. Start at 1 when you need the previous item.

```js
const readings = [4, 7, 5];
for (let i = 1; i < readings.length; i++) {
  console.log(readings[i] - readings[i - 1]); // 3, -2
}
```

Use `continue` to skip the rest of this pass and `break` to leave the loop. Inside a function, `return` exits the whole function.

```js
for (const score of [0, 4, 9, 6]) {
  if (score === 0) continue;
  if (score > 8) break;
  console.log(score); // 4
}
```

## While and do...while

`while` checks before the first pass. `do...while` checks after each pass, so its body runs at least once. Make sure each pass moves toward the stopping condition.

```js
let remaining = 3;
while (remaining > 0) {
  console.log(remaining); // 3, 2, 1
  remaining--;
}

let number = 0;
do {
  console.log(number % 10); // 0
  number = Math.floor(number / 10);
} while (number > 0);
```

## Looping over class instances

An array of instances works like an array of plain objects. You can call each instance's methods inside the loop.

```js
class Player {
  constructor(name, score) {
    this.name = name;
    this.score = score;
  }

  passed() {
    return this.score >= 70;
  }
}

const players = [new Player("Mia", 80), new Player("Kai", 60)];
for (const player of players) {
  if (player.passed()) console.log(player.name); // Mia
}
```

To inspect one instance's public fields, use `Object.entries(players[0])`. It gives you `name` and `score`. The `passed` method lives on the class prototype.

To loop directly over a collection instance, give its class a `Symbol.iterator` method. The `*` marks a generator and `yield` hands one value to the loop at a time.

```js
class Team {
  constructor(players) {
    this.players = players;
  }

  *[Symbol.iterator]() {
    for (const player of this.players) {
      yield player;
    }
  }
}

const team = new Team(players);
for (const player of team) {
  console.log(player.name); // Mia, Kai
}
```

When you want every item from an existing iterable, `yield* this.players` is shorthand for the loop inside the generator. Exercise 8 uses this form.

## Nested loops in a deck of cards

In [example4.js](example4.js), `new Deck()` builds 52 `Card` instances. The outer loop picks a suit. The inner loop goes through all 13 ranks for that suit before the outer loop moves on to the next suit.

The deck treats the last array element as the top card. `deck.shuffle()` swaps cards in place, `deck.size()` counts the remaining cards, and `deck.discard()` removes and returns the top card. A `for...of` loop lets you look at the cards from top to bottom without removing them.

## Run the examples and exercises

From `Javascript/concepts/loops`, run a file with Node.js, for example `node example2.js`. Each exercise includes a function to complete and a set of test cases. Rerun the file until every case passes.

| File | What to practice |
| --- | --- |
| [example1.js](example1.js) | Index loops, skipping values, and stopping early |
| [example2.js](example2.js) | Destructuring test cases, numbered entries, and object properties |
| [example3.js](example3.js) | Class instances and a custom iterator |
| [example4.js](example4.js) | Build, shuffle, and inspect a deck of cards |
| [exercise1.js](exercise1.js) | Add positive numbers with `for...of` |
| [exercise2.js](exercise2.js) | Find the first adjacent repeat with an index |
| [exercise3.js](exercise3.js) | Count digits with `do...while` |
| [exercise4.js](exercise4.js) | Read fields from an array of objects |
| [exercise5.js](exercise5.js) | Find keys in a plain object |
| [exercise6.js](exercise6.js) | Find a seat using `entries()` |
| [exercise7.js](exercise7.js) | Call methods on class instances |
| [exercise8.js](exercise8.js) | Search an iterable collection and stop early |
