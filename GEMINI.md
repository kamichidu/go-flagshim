# Go-Flagshim Repository Mandates (`GEMINI.md`)

This file contains foundational mandates, workflows, and guidelines for the `go-flagshim` workspace. These instructions take absolute precedence over general defaults.

---

## 1. Repository Authority

Before making architectural, behavioral, or public API changes:

1. Read this `GEMINI.md`.
2. Inspect the `example/` directory to understand the intended public usage.
3. Inspect the current implementation.

> [!IMPORTANT]
> - Do not infer public API contracts solely from implementation details.
> - If the implementation and examples disagree, report the discrepancy instead of silently choosing one side.

---

## 2. Public API Contract

- **Documentation as Code:** Files under the `example/` directory are treated as executable documentation of the public API.
- **Examples are normative:** They define the intended public usage of the library and are expected to be copied, adapted, and used as reference implementations.
- **Care in Modification:** Treat changes to examples with the same care as changes to exported APIs.

### Compatibility

Public APIs, parse behavior, context propagation, help output, and documented examples are compatibility surfaces.

Treat changes to them as compatibility changes unless explicitly decided otherwise.

---

## 3. Core Principles

### Observe First
Observe concrete facts before interpreting intent.

**Prefer:**
- Public APIs
- Examples
- Tests
- Package boundaries
- Runtime behavior

*Avoid inventing intent from partial implementations or historical leftovers.*

### Responsibilities are explicit

- **Command path** constructs context.
- **`FlagSet`** defines parse boundaries.
- **Leaf commands** consume accumulated state.

*Do not blur these boundaries for convenience.*

### Architecture Before Convenience
- Prefer simple, local mechanisms over broad abstractions.
- Do not introduce new concepts or abstractions without an actual architectural boundary.

---

## 4. Implementation Workflow

For non-trivial changes, follow this sequential procedure:

1. Identify the intended public behavior.
2. Inspect examples and tests.
3. Make the smallest coherent change.
4. Update tests when contracts change.
5. Run the repository lint and test commands.
6. Summarize what changed and what remains unverified.

---

## 5. Testing

- **Contract Protection:** Tests should protect contracts, not merely mirror implementation details.
- **API Contracts:** Compatibility-oriented tests (including help output, aliases, parse behavior, and context propagation) should be treated as long-lived API contracts.
- **CI Stability:** Do not weaken or remove tests merely to satisfy `CI`.

---

## 6. Examples

- **Demonstrate Best Practice:** Examples should demonstrate the best way to use the library.
- **API Clarity Over Linters:** Do not introduce code whose primary purpose is satisfying linters if it makes the public API harder to understand.
- **Patterns to Avoid:**
  - `` `_ = fs.FlagSet` ``
  - Meaningless no-op references
  - Examples that exist only to satisfy coverage or lint
- **Readability & Correctness:** Examples should optimize for readability, correctness, and idiomatic usage.

---

## 7. Error Handling

- **No Silent Ignorance:** Do not silently ignore errors that may affect correctness, compatibility, or user-visible behavior.
- **Design Decisions:** Ignoring an error is a design decision, not a formatting choice.
- **Explicit Expression:** If an error is intentionally treated as non-fatal, express that decision explicitly in code (for example, by logging, wrapping, branching, or using a helper that documents the intent).
- **No Meaningless Suppression:** Do not satisfy linters by introducing linter-driven error suppression that obscures the design intent.

---

## 8. Review Checklist

When reviewing changes, verify the following:

- [ ] Does this preserve the intended public API?
- [ ] Are examples still the recommended usage?
- [ ] Are responsibility boundaries still explicit?
- [ ] Are tests protecting the intended contract?
- [ ] Is any new abstraction justified?
- [ ] Is lint satisfied without reducing code clarity?
- [ ] Is the implementation simpler than the state space it replaces?
