# JavaScript arrow functions

An arrow function is a function expression that uses `=>` between its parameters and its body. You can assign it to a variable and call it like any other function.

## Reading the syntax

These two functions both double a number.

```js
function double(number) {
  return number * 2;
}

const twice = number => number * 2;

console.log(double(4)); // 8
console.log(twice(4));  // 8
```

With one simple parameter, the parentheses are optional. Use parentheses for zero parameters, multiple parameters, or a default value.

```js
const getUnit = () => "kg";
const add = (a, b) => a + b;
const greet = (name = "friend") => `Hello, ${name}!`;

console.log(getUnit());    // "kg"
console.log(add(3, 5));    // 8
console.log(greet());      // "Hello, friend!"
```

## Implicit and explicit returns

When the body is a single expression, JavaScript returns its value automatically. This is an **implicit return**.

```js
const square = n => n * n;
```

Braces open a block. Use a block when you need several statements and write `return` explicitly to send a value back.

```js
const area = (width, height) => {
  const result = width * height;
  return result;
};

const missingReturn = n => {
  n * n;
};

console.log(area(3, 4));       // 12
console.log(missingReturn(5)); // undefined
```

To return an object implicitly, wrap the object in parentheses. That tells JavaScript to read the braces as an object literal.

```js
const makeBook = title => ({ title, available: true });

console.log(makeBook("Dune")); // { title: "Dune", available: true }
```

## Passing an arrow function as a callback

A callback is a function you pass to another function to call. Here, `filter` calls its callback once per number and keeps the numbers that pass the test. Then `map` calls its callback on each remaining number and collects the results.

```js
const numbers = [1, 2, 3, 4];
const evens = numbers.filter(n => n % 2 === 0);
const doubled = evens.map(n => n * 2);

console.log(evens);   // [2, 4]
console.log(doubled); // [4, 8]
```

## How arrow functions handle `this`

An arrow function uses `this` from its surrounding scope. This is called **lexical this**. In the example below, calling `cart.total()` sets `this` to `cart` inside the regular method. The arrow callback can then read `this.taxRate` from that method.

```js
const cart = {
  taxRate: 0.1,
  pricesWithTax(prices) {
    return prices.map(price => price * (1 + this.taxRate));
  },
};

console.log(cart.pricesWithTax([10, 20])); // [11, 22]
```

Use regular method syntax when a method needs `this` to refer to the object calling it. An arrow assigned directly to an object property still takes `this` from the surrounding scope.

Arrow functions also lack their own `arguments` object. Use a rest parameter like `(...values) => values.length` to collect arguments. For a constructor called with `new`, use a class or a regular function.

## Returning a function

In [example4.js](example4.js), `makePriceFilter(10)` gives you a function. Save it as `upTo10`, then call `upTo10(prices)` when you have a list to filter. The function remembers the limit you chose. This is called a **closure**.

In [example5.js](example5.js), the same two steps work with `map`. Choose a multiplier first, then give the returned function a list of numbers.

## Run the examples and exercises

From this directory, run each file with Node.js.

| Command | What to try |
| --- | --- |
| `node example1.js` | Compare parameter lists and return styles. |
| `node example2.js` | Filter a list and turn each match into an object. |
| `node example3.js` | Use an arrow callback that reads `this` from a method. |
| `node example4.js` | Create two price filters and try both on the same list. |
| `node example5.js` | Create functions that double or triple every number in a list. |
| `node exercise1.js` | Calculate a price after a percentage discount. |
| `node exercise2.js` | Collect the names of students who passed. |
| `node exercise3.js` | [Number a list of tasks](exercise3.js) with `map` and the callback index. |
| `node exercise4.js` | [Keep numbers in a range](exercise4.js) with `filter`. |
| `node exercise5.js` | [Clean up usernames](exercise5.js) with `map` and `filter`. |
| `node exercise6.js` | [Total a shopping cart](exercise6.js) with `reduce`. |
| `node exercise7.js` | [Rank players by score](exercise7.js) with `sort` and `map`. |
| `node exercise8.js` | [Build a reusable price filter](exercise8.js) with a closure. |

Each exercise starts with an empty arrow function. Run it once to see the expected and actual results, then fill in the body and rerun it. The script reports each case and exits with code 1 if any case fails.
