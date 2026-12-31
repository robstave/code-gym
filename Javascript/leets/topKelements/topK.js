/**
 * @param {number[]} nums
 * @param {number} k
 * @return {number[]}
 */
var topKFrequent = function (nums, k) {
  let m = new Map();

  for (i = 0; i < nums.length; i++) {
    let value = nums[i];

    if (m.has(value)) {
      let count = m.get(value);
      m.set(value, count+1);
    } else {
      m.set(value, 1);
    }
  }

  let entries = [...m.entries()].sort((a,b) => a-b)
  let topKEntries = entries.slice(0,k)
  return topKEntries.map(([num]) => num);

};
console.log("--");

console.log(topKFrequent([1, 1, 1, 2, 2, 3], 2)); // Expected [1, 2]
console.log(topKFrequent([7, 4, 4, 4], 1)); // Expected [4]
console.log(topKFrequent([5, -1, 5, -1, -1, 0], 2)); // Expected [-1, 5]
