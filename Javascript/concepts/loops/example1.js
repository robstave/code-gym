const readings = [4, -1, 6, 0, 8];

// Visit every position, starting at the last index.
for (let i = readings.length - 1; i >= 0; i--) {
  console.log(i, readings[i]);
}
// 4 8, 3 0, 2 6, 1 -1, 0 4

// Skip invalid readings and stop at the first zero.
let total = 0;
for (const reading of readings) {
  if (reading < 0) continue;
  if (reading === 0) break;
  total += reading;
}
console.log(total); // 10

// Keep dividing by 2 while the number is positive and even.
let number = 24;
while (number > 0 && number % 2 === 0) {
  number /= 2;
}
console.log(number); // 3
