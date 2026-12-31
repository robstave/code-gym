// A single expression returns its value automatically.
const double = number => number * 2;
const multiply = (a, b) => a * b;

const triple = number => number*3
const incr = num => num + 1

 
// A block lets you name intermediate values.
const getMinutes = (hours, minutes = 0) => {
  const minutesFromHours = hours * 60;
  return minutesFromHours + minutes;
};

console.log(double(6)); // 12
console.log(multiply(3, 5)); // 15

console.log(triple(3)); // 9

console.log(incr(3)); // 4

console.log(getMinutes(2)); // 120
console.log(getMinutes(2, 30)); // 150
