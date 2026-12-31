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
