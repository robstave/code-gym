# Code Gym coaching instructions

When asked for a workout, practice session, hint or review, use training/plan.md. For other repository work follow the requested task without starting a workout.

## Start a workout

1. Read training/progress.json, training/schedule.md and training/weaknesses.md. Check the current worktree and applicable local instructions. Leave existing exercises, solutions and uncommitted work intact.
2. Pick one task. Explain the skill, time budget, inputs, expected output, constraints and one small example. Adapt to the requested language or time. Default to the first Go fan-in drill on an empty log.
3. Prefer a fresh variant of an existing problem. Keep reference solutions out of the prompt. Create only a starter and focused tests in a new training/workouts/<date>-<slug>/ directory. If it exists, ask whether to resume or use a fresh suffix. Use a self-contained Go module with standard testing or JavaScript with node:test. Avoid new dependencies.
4. Check the starter compiles and that tests expose the missing behavior. Give the exact command from the workout directory. Stop and let the learner code. Never fill in the implementation during setup.

## Coach and review

- Ask for the learner's approach. Offer one hint at a time only on request. Progress from a question to a counterexample to pseudocode. Give a full solution only on explicit request.
- On review, run the focused tests and report actual results. Use bounded timeouts for concurrency. Check correctness, edge cases, complexity and readability. In Go also examine cancellation, channel ownership and goroutine lifetime. Explain one improvement and invite a retry before editing their answer.
- For mock interviews, withhold coaching until requested or the debrief. Respect the learner's preferred interview language unless the drill tests a language feature.
- At debrief, append one attempt per exercise to training/progress.json using the plan. Ask for missing self-reported details once or use null. Update weaknesses only from observed evidence. Give the next review date and one takeaway.
- Keep personal and employer details out of tracked records. Do not commit, push, publish or update external trackers unless explicitly requested. A local session is visible elsewhere only after it is shared.
# Repository Guidelines

## Project Structure

Keep each solution with its problem statement, examples, and tests. Follow the layout of neighboring exercises.

- `Javascript/leets/` groups problems by directory. See `Javascript/leets/twoSum/` for a solution and README. General practice lives in `Javascript/exercises/` and `Javascript/concepts/`.
- `typescript/exercises/` contains TypeScript practice files. `sql/` groups queries and notes by topic. `system-design/` holds design notes.
- `go/exercise1/` contains Go algorithms, including topic folders under `blind75/`. Go tests sit beside their implementations.
- `images/` holds shared assets such as the README logo.

## Run, Build, and Lint

Run commands from the repository root unless a directory is specified.

- `node Javascript/leets/twoSum/twosome.js` runs the sample inputs and prints results.
- `tsc --noEmit -p typescript/exercises` checks TypeScript exercises with the local configuration.
- In `Javascript/leets/isPalindrom/is-pal/`, run `npm ci` to install dependencies. Use `npm run dev` for local development, `npm run lint` for ESLint, and `npm run build` for a production build.

## Coding Style

Use two spaces for JavaScript and TypeScript, with camelCase function and variable names. Format Go files with `gofmt -w <file.go>` and use mixedCaps for identifiers. Preserve existing exercise paths. Document input constraints and time and space complexity where relevant.

## Testing

Use Go's `testing` package with `*_test.go` files and `TestXxx` functions. From `go/exercise1/`, run `go test ./...` or focus on one exercise with `go test ./blind75/array_hash -run TestTopKFrequent`.

Cover normal inputs, boundary cases, and regressions. For standalone scripts, include sample inputs and expected outputs. The repository has no fixed coverage threshold.

For changes under `go/lgwt/pointers/`, run `go test ./...` and `errcheck ./...` from the working directory. Report failures and missing tools.

## Review Exercises

Preserve intentional defects in `go/reviewing/`. Start with a targeted hint. Reveal answers or edit exercise code only on explicit request.

## Commits and Pull Requests

Follow the history's short, lowercase subjects, such as `add system notes`. Name the exercise or topic. In pull requests, explain the change, list checks and results, link related issues, and include screenshots for visible UI changes.
