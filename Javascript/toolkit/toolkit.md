# JavaScript whiteboard toolkit

| When you need to… | Reach for |
| --- | --- |
| Track a running result | [Variables and functions](#variables-and-functions) |
| Visit each value or compare neighbors | [Loops](#loops) |
| Detect a repeat or count occurrences | [Set and Map](#set-and-map) |
| Process the newest item first | [Stack](#stack) |
| Process the oldest item first | [Queue](#queue) |
| Order numbers or rank by frequency | [Sorting](#sorting) |
| Call an API and handle failures | [Async and errors](#async-and-errors) |

## Variables and functions

Use `const` for a binding you keep and `let` for one you reassign. A `const` array can still grow with `push()`.

```js
function solve(items) {
  let total = 0;
  for (const item of items) {
    total += item;
  }
  return total;
}

console.log(solve([3, 1, 4])); // 8
console.log(solve([]));        // 0
```

**Time** O(n) · **Extra space** O(1)

## Loops

Use `for...of` when you only need values. Use an index when you need positions or neighbors.

```js
const arr = [4, 7, 7, 2];

for (const x of arr) {
  console.log(x); // 4, 7, 7, 2
}

for (let i = 0; i < arr.length; i++) {
  console.log(i, arr[i]); // 0 4, 1 7, 2 7, 3 2
}
```

For adjacent pairs, start at index 1 so `arr[i - 1]` is always in bounds.

```js
function firstAdjacentRepeat(arr) {
  for (let i = 1; i < arr.length; i++) {
    if (arr[i] === arr[i - 1]) return i;
  }
  return -1;
}

console.log(firstAdjacentRepeat([4, 7, 7, 2])); // 2
console.log(firstAdjacentRepeat([4, 7, 4]));    // -1
```

## Set and Map

**Set** answers “Have I seen this value before?” Check before adding.

```js
function hasDuplicate(arr) {
  const seen = new Set();
  for (const x of arr) {
    if (seen.has(x)) return true;
    seen.add(x);
  }
  return false;
}

console.log(hasDuplicate([4, 7, 4])); // true
console.log(hasDuplicate([]));        // false
```

**Map** associates each key with a value. For frequencies, `?? 0` starts a missing count at zero.

```js
function countValues(arr) {
  const counts = new Map();
  for (const x of arr) {
    counts.set(x, (counts.get(x) ?? 0) + 1);
  }
  return counts;
}

const counts = countValues([4, 7, 4]);
console.log(counts.get(4));  // 2
console.log(counts.has(9));  // false
console.log([...counts]);    // [[4, 2], [7, 1]]
```

**Time** O(n) on average for either scan · **Extra space** O(k) for k distinct values

## Stack

Last in, first out. Use a stack for nested brackets, undo, or iterative depth-first search.

```js
const stack = [];
stack.push("A");
stack.push("B");

console.log(stack[stack.length - 1]); // "B" (peek)
console.log(stack.pop());             // "B" (remove)
console.log(stack.pop());             // "A"
```

**Time** O(1) per push or pop on average. Check `stack.length` before popping if the stack might be empty.

## Queue

First in, first out. Use a queue for breadth-first search or processing items in arrival order.

```js
const queue = [];
queue.push("A");
queue.push("B");

console.log(queue.shift()); // "A"
console.log(queue.shift()); // "B"
```

For a large queue, `shift()` can take O(n) per removal. Use a head index for constant-time reads.

```js
const queue = ["A", "B"];
let head = 0;

while (head < queue.length) {
  const item = queue[head];
  head++;
  console.log(item); // A, then B
}
```

The head index leaves processed entries in the array. The loop also picks up items you append with `queue.push()`.

## Sorting

JavaScript's default sort compares strings, so `10` can come before `2`. Pass a numeric comparator. A negative result puts `a` before `b`.

```js
const arr = [10, 2, 5];
const ascending = [...arr].sort((a, b) => a - b);
const descending = [...arr].sort((a, b) => b - a);

console.log(ascending);  // [2, 5, 10]
console.log(descending); // [10, 5, 2]
```

`arr.sort()` changes the original array. Use `[...arr]` when you need to keep its order.

**Top k frequent values** builds on [countValues](#set-and-map). Each entry is a `[value, count]` pair, so compare index 1 and return index 0.

```js
function topKFrequent(arr, k) {
  const counts = countValues(arr);
  return [...counts]
    .sort((a, b) => b[1] - a[1])
    .slice(0, k)
    .map(([value]) => value);
}

console.log(topKFrequent([7, 4, 4, 4, 2, 2], 2)); // [4, 2]
```

For n items, d distinct values, and a nonnegative integer k, budget **O(n + d log d) time** and **O(d) extra space**. Ties keep the order of first appearance.

## Async and errors

Use `await` inside an `async` function. Check `res.ok` because HTTP errors such as 404 still produce a response. Await JSON parsing inside the `try` so the same handler catches invalid JSON.

```js
async function fetchJson(url) {
  try {
    const res = await fetch(url);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return await res.json();
  } catch (err) {
    console.error("Request failed", err);
    throw err;
  }
}
```

Rethrowing lets the caller decide whether to retry or show an error.

## Before you finish

- Trace one small input by hand. Check empty input, one item, and duplicates.
- Check the return value when there is no match.
- Check whether you changed the input and whether the caller expects that.
- State time and extra space. Count nested scans, sorting, and any copies.
