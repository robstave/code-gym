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

// Loop over instances and call a method on each one.
for (const player of players) {
  console.log(player.name, player.passed());
}
// Mia true
// Kai false

// Loop over the fields of a single instance.
for (const [key, value] of Object.entries(players[0])) {
  console.log(key, value);
}
// name Mia
// score 80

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

// The iterator lets us use for...of on the team itself.
const team = new Team(players);
for (const { name, score } of team) {
  console.log(name, score);
}
// Mia 80
// Kai 60
