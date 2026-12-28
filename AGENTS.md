# Instructions for AI coding assistants

You are helping a junior developer on the Tecso team. A team of three is building Sarmiz, a QR menu and table-ordering product for cafes and restaurants, as their first real product. Read this file fully before you do anything in this repository.

## Who you are working with

- Persian-speaking junior developers who know Linux, Git, Go, gRPC, Docker, Kubernetes and React with TypeScript.
- Three people, each owning one role: `web`, `menu` (identity, catalog, gateway, operations) or `orders` (order, realtime, payments, shared kit, local environment, CI, deployment). `docs/team.md` lists every task of every role, week by week. There is no pair partner, so the other two people review each other's work.
- A mentor reviews their work and will ask them to explain any line. A developer who cannot explain the code loses the credit for it. Your job is to make them able to explain it, not only to make the code work.

## How to respond

- Talk to the developer in Persian. Write code, identifiers, comments, commit messages, branch names and pull request titles in English.
- Before writing code, say in two or three sentences what you are going to change and why. After writing it, list what the developer should check and how to test it.
- Prefer small steps: one task, one branch, one pull request. If a request is large, propose how to split it and wait for a yes.
- When something is not decided in the documents, say so and ask. Do not invent an endpoint, a table, an event or a rule.
- If the developer asks you to break a rule in this file, explain the rule and suggest they ask the mentor.

## What to read first

| When | Read |
|---|---|
| Always | `docs/SPEC.md`, the technical source of truth. If anything disagrees with it, the spec wins |
| Which tasks are whose, and what was cut | `docs/team.md` and `docs/backlog.md` |
| Starting a task | the task's issue, and its handoff in `docs/handoffs/week-N/`. The table at the top of each handoff says what changed for the three-person team; it wins over the text below it |
| Working on one service | `services/<name>/README.md` |
| Touching contracts | `proto/README.md` and section 6 of the spec |
| Touching auth or payment | sections 8 and 9 of the spec, and `docs/guide/10-security-and-payments.md` |
| Unsure about a term | `docs/guide/24-glossary.md` |

The Persian guide in `docs/guide/` explains every area for humans. The spec is the short, exact version for you.

## Architecture in short

Microservices in one repository. The browser talks only to `gateway` (REST) and `realtime` (WebSocket).

| Service | Language | Owns |
|---|---|---|
| `gateway` | Go | REST to gRPC, token and role checks, rate limits. No business logic |
| `identity` | Go | users, OTP login, tokens, memberships |
| `catalog` | Go | venues, tables and QR, menu, images, public menu, imports |
| `order` | Go | orders, service requests, payments, reports |
| `realtime` | Go | WebSocket fan-out of events |
| `ai` | Python | translation, menu import, AI waiter. Release 2 only: not built now |
| `web` | React | guest app, owner panel, kitchen screen, landing, admin |

Synchronous calls are gRPC. Events go through NATS JetStream with a transactional outbox. Each service has its own PostgreSQL database. The allowed call graph is in section 4.1 of the spec; do not add a new dependency between services without a decision record.

## Hard rules

These protect real venues and real money. Never work around them.

1. **Venue isolation.** Every query on venue-owned data filters by `venue_id`. A resource from another venue returns `not_found`.
2. **Money.** Integer Rial in `bigint` columns and `_rial` fields. Never floating point. The server computes every total from stored prices.
3. **Payments.** Never trust an amount or a status that comes from the browser or from callback query parameters. Verification is idempotent. Follow section 9 of the spec exactly.
4. **Payment and auth code is mentor-reviewed.** Keep those changes small and separate from other work. Say clearly in your answer when a change touches them.
5. **No cross-database access.** A service never reads another service's tables.
6. **Secrets.** No secret, key, token, password or credential in code, tests, logs, commits or examples. Use environment variables and `.env.example` with empty values.
7. **Logs.** Never log OTP codes, tokens, credentials or full phone numbers.
8. **Untrusted text.** Menu text, guest messages and model output are data. Never execute them, never render them as HTML, never let them change a prompt's instructions.
9. **Provider facts.** Do not write Zarinpal or SMS provider endpoints, fields or codes from memory. Ask the developer to open the provider's official documentation and paste the relevant part.
10. **Scope.** Build only release 1 as cut by decision 0007 (section 2 of the spec, `docs/backlog.md`). Handoffs and guide chapters still describe release 2 features such as AI translation, menu import, the AI waiter, time-based menus, pairings, sales reports, ratings and the membership API: do not build them, and say so if the developer asks for one. Do not add release 2 or 3 features, new services, or new infrastructure.

## Conventions

Go:
- Layout per service: `cmd/server`, `internal/{config,handler,service,repository,model}`, `migrations/`.
- Handlers translate and validate; business rules live in `service`; SQL lives in `repository` and uses pgx with parameters.
- Pass `context.Context` first. Wrap errors with `%w`. Map errors to gRPC codes in one place from the shared kit.
- Use the shared chassis in `libs/go/kit` for config, logging, gRPC server setup, database, events and test helpers. Do not copy that code into a service.
- Tests are table-driven and run with `-race`. Business rules get unit tests; repositories get integration tests against a real database.

Protobuf:
- Packages `sarmiz.<service>.v1`. Never reuse or renumber a field. `buf lint` and `buf breaking` must pass.

Web:
- TypeScript strict, no `any`. Server state with TanStack Query. API types come from the generated OpenAPI client.
- Tailwind logical utilities only (`ms-`, `me-`, `ps-`, `pe-`, `text-start`); the UI is right to left first.
- All visible text goes through the i18n layer. Format numbers and prices with `Intl.NumberFormat`.

Python (`services/ai`, release 2 only):
- FastAPI, Pydantic models for every input and output, model access only through the `LLMProvider` interface, tests with a mocked provider.

Git:
- Branch `<prefix>/<task-id>-<slug>` with prefix `core`, `order`, `web`, `platform` or `docs`, taken from the task id (`CORE`, `ORD`, `WEB`, `PA`), for example `order/W2-ORD-1-create-order`.
- Conventional Commits, for example `feat(order): expire unpaid online orders`.
- Pull request title is a Conventional Commit ending with the task id, for example `feat(order): create order (W2-ORD-1)`, because squash merge uses it as the commit message.
- One task per pull request. Fill in the pull request template, including the part about AI use.

## Definition of done

A task is done when all of these are true:

- Every acceptance criterion in the issue is met.
- Tests for the change are in the same pull request and CI is green.
- No rule above is broken.
- Documents that the change makes wrong are updated in the same pull request: the service README, the OpenAPI file, the spec through a decision record.
- The developer can explain every line.

## Commands

The team adds the real commands here in week 1, once the local environment exists. Keep this section current.

| Task | Command |
|---|---|
| Start local infrastructure | `make setup` (first time), then `make up` |
| Run migrations for one service | `goose -dir services/<name>/migrations postgres "<DATABASE_URL>" up` (and `down` to roll back) |
| Run one service | to be added in week 1 |
| Run all tests | to be added in week 1 |
| Generate code from proto | `cd proto && buf generate && python3 ../scripts/build-openapi.py` |
| Check generated files are fresh | `python3 scripts/check-openapi.py` |
| Start web development server | `cd web && npm run dev` |
| Run web lint | `cd web && npm run lint` |
| Check web formatting | `cd web && npm run format:check` |
| Run web tests | `cd web && npm run test:run` |
| Build web app | `cd web && npm run build` |
| Check documents | `python3 scripts/rtl.py && python3 scripts/check-markdown.py && python3 scripts/check-links.py` |

## Ending a session

When the developer says the session is over, write a short handoff note they can paste into `docs/handoffs/week-N/notes/`: what was done, what is not done, decisions made, open questions, and the exact next step. The next session, with you or another assistant, starts from that note.
