# Object-oriented programming (OOP)

## Explain it in 30 seconds

Object-oriented programming organizes software around objects that combine state and behavior. Each object controls its own state and exposes operations other code can use. For example, a monitoring service can ask a sender to deliver an alert without knowing how email or SMS works.

## Building blocks

| Term | Meaning | JavaScript example |
| --- | --- | --- |
| Class | A blueprint for instances | `EmailAlert` |
| Object | One particular instance | `new EmailAlert("Disk full")` |
| Attribute or field | State stored on an object | `#message` |
| Method | An operation an object offers | `send()` |

## Four pillars

| Principle | Memory cue | Where to look below |
| --- | --- | --- |
| Encapsulation | Who can change the data? | The constructor rejects blank messages. Outside code cannot overwrite the private field. |
| Abstraction | What does the caller need to know? | The caller only needs the contract that `send()` returns a delivery preview. |
| Inheritance | What does the subtype get from its parent? | Both subclasses inherit `text()` from `Alert`. |
| Polymorphism | Same call, different behavior. | The same `alert.send()` call produces email or SMS output depending on the object. |

**Encapsulation vs. abstraction** — A private balance protects account state. A `withdraw(amount)` method gives callers a useful operation and hides the bookkeeping. An unrestricted `setBalance()` could undo the protection even if the field stays private.

## JavaScript walkthrough

Save as `demo.js` and run `node demo.js`. Both examples print previews without sending messages.

```js
class Alert {
  #message;

  constructor(message) {
    if (!message.trim()) throw new Error("Empty alert");
    this.#message = message;
  }

  text() {
    return this.#message;
  }
}

class EmailAlert extends Alert {
  send() { return "Email: " + this.text(); }
}

class SMSAlert extends Alert {
  send() { return "SMS: " + this.text(); }
}

function notify(alert) {
  console.log(alert.send());
}

notify(new EmailAlert("Disk full"));
notify(new SMSAlert("Disk full"));
```

Try `new EmailAlert(" ")`. The parent constructor rejects it before a caller can use the invalid alert. Now add a third channel. Which function can stay unchanged?

## Go walkthrough

Save as `demo.go` and run `go run demo.go`. This version moves the delivery behavior into a separate dependency. A notifier **has a** sender. In the JavaScript version, an email alert **is an** alert.

```go
package main

import "fmt"

type Sender interface {
	Send(message string) string
}

type Email struct{}
type SMS struct{}

func (Email) Send(message string) string { return "Email: " + message }
func (SMS) Send(message string) string   { return "SMS: " + message }

type Notifier struct {
	sender Sender
}

func (n Notifier) Notify(message string) {
	fmt.Println(n.sender.Send(message))
}

func main() {
	Notifier{sender: Email{}}.Notify("Disk full")
	Notifier{sender: SMS{}}.Notify("Disk full")
}
```

Expected output from either example

```text
Email: Disk full
SMS: Disk full
```

## Interview follow-ups

- **Does polymorphism require inheritance?** No. Both Go types satisfy `Sender` implicitly because their method signatures match. JavaScript can also call `send()` on unrelated objects.
- **Is Go embedding inheritance?** No. Embedding can promote methods. The outer type remains distinct from the embedded type. This example uses a named field for composition.
- **How does Go protect state?** Lowercase fields are unexported. Other code in the same package can still access them, unlike JavaScript's class-private fields.
- **When would you favor composition?** When behaviors vary independently. If alerts vary by severity and delivery channel, pass severity as data and inject a sender. That avoids subclasses for every combination.

## Related notes

- [JavaScript classes and object literals](../Javascript/concepts/class-vs-object_literal.md)
- [Go interface and struct composition](../go/notes/interface/composition/example.go)
- [MDN on object-oriented programming](https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Advanced_JavaScript_objects/Object-oriented_programming)

[Back to interview prep](../README.md#interview-prep)
