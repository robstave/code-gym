var calcWater = function (rightHeight, leftHeight, width) {
  return Math.min(rightHeight, leftHeight) * width;
};

/**
 * @param {number[]} height
 * @return {number}
 */
var maxArea = function (height) {
  // set up two pointers
  let left = 0;
  let right = height.length - 1;

  let max = 0;
  while (left < right) {
    const water = calcWater(height[left], height[right], right - left);
    max = Math.max(water, max);
    if (height[left] > height[right]) {
      right--;
    } else {
      left++;
    }
  }

  return max;
};

let height1 = [1, 8, 6, 2, 5, 4, 8, 3, 7];

//console.log("----", calcWater(2, 8, 9));

console.log("Found: " + maxArea(height1) + " expected: 49");
console.log("Found: " + maxArea([1, 1]) + " expected: 1");
console.log("Found: " + maxArea([4, 2, 1, 4]) + " expected: 12");
console.log("Found: " + maxArea([1, 2, 3, 4, 5]) + " expected: 6");
console.log("Found: " + maxArea([0, 3, 0, 3, 0]) + " expected: 6");
console.log("Found: " + maxArea([0, 0]) + " expected: 0");
