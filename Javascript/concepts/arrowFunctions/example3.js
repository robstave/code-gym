const scoreboard = {
  bonus: 5,
  passingScore: 70,

  grade(scores) {
    // Both callbacks inherit this from the grade method.
    return scores
      .map(score => score + this.bonus)
      .filter(score => score >= this.passingScore);
  },
};

const scores = [60, 65, 80];
console.log(scoreboard.grade(scores)); // [70, 85]

// The same method can use a different object's settings.
const practice = { ...scoreboard, bonus: 10 };
console.log(practice.grade(scores)); // [70, 75, 90]
