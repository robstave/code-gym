const { isDeepStrictEqual } = require("node:util");

class Ticket {
  constructor(id, ridesLeft) {
    this.id = id;
    this.ridesLeft = ridesLeft;
  }

  isValid() {
    return this.ridesLeft > 0;
  }
}

// Loop over the Ticket instances and call isValid() on each one.
// Return the IDs of valid tickets in their original order.
const validIds = (tickets) => {
  validTicketIds = [];
  for (let ticket of tickets) {
    if (ticket.isValid()) {
      validTicketIds.push(ticket.id);
    }
  }

  return validTicketIds;
};

const cases = [
  {
    tickets: [new Ticket("A", 2), new Ticket("B", 0), new Ticket("C", 1)],
    expected: ["A", "C"],
  },
  { tickets: [new Ticket("D", 0)], expected: [] },
  { tickets: [new Ticket("E", 1)], expected: ["E"] },
  { tickets: [], expected: [] },
];

for (const { tickets, expected } of cases) {
  const actual = validIds(tickets);
  const passed = isDeepStrictEqual(actual, expected);
  console.log(passed ? "PASS" : "FAIL", { tickets, expected, actual });
  if (!passed) process.exitCode = 1;
}
