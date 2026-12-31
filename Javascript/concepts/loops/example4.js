class Card {
  constructor(rank, suit) {
    this.rank = rank;
    this.suit = suit;
  }

  toString() {
    return `${this.rank} of ${this.suit}`;
  }
}

class Deck {
  constructor() {
    this.cards = [];
    const suits = ["Clubs", "Diamonds", "Hearts", "Spades"];
    const ranks = ["Ace", "2", "3", "4", "5", "6", "7", "8", "9", "10", "Jack", "Queen", "King"];

    // For each of the 4 suits, create all 13 ranks.
    for (const suit of suits) {
      for (const rank of ranks) {
        this.cards.push(new Card(rank, suit));
      }
    }
  }

  size() {
    return this.cards.length;
  }

  shuffle() {
    // Fisher-Yates shuffle. Put one random card in position i each pass.
    for (let i = this.cards.length - 1; i > 0; i--) {
      // Pick an index from 0 through i, including i itself.
      const j = Math.floor(Math.random() * (i + 1));
      const card = this.cards[i];
      this.cards[i] = this.cards[j];
      this.cards[j] = card;
    }
  }

  discard() {
    // The last card in the array is the top of the deck.
    return this.cards.pop(); // Returns undefined if the deck is empty.
  }

  *[Symbol.iterator]() {
    // Visit cards from top to bottom without removing them.
    for (let i = this.cards.length - 1; i >= 0; i--) {
      yield this.cards[i];
    }
  }
}

const deck = new Deck();
console.log("New deck:", deck.size()); // 52

deck.shuffle();
console.log("After shuffling:", deck.size()); // 52

// Looking at the top three cards leaves them in the deck.
let shown = 0;
for (const card of deck) {
  console.log("Card:", card.toString());
  shown++;
  if (shown === 3) break;
}

const discarded = deck.discard();
console.log("Discarded:", discarded.toString()); // The first card shown above.
console.log("Remaining:", deck.size()); // 51
