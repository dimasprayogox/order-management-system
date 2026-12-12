# AGENTS.md

## Project Overview

Build a simple Order & Stock Management web application for the Junior Fullstack Engineer technical test.

The application allows an admin to manage products and stock, and allows a seeded customer to place orders. Stock is deducted when an order is created and restored when an active order is cancelled.

Read the project documentation before making changes:
- `docs/PRD.md` — product scope and functional requirements.
- `docs/ARCHITECTURE.md` — application structure and implementation boundaries.
- `docs/DATABASE.md` — relational schema and data integrity rules.
- `docs/API.md` — REST API contract.
- `docs/TESTING.md` — required test scenarios.
- `docs/IMPLEMENTATION_PLAN.md` — suggested implementation order.
- `docs/DESIGN.md` — design ui standart.

## Technology Stack

### Backend
- Go
- Gin, Echo, Fiber, or `net/http` (choose one and use it consistently)
- PostgreSQL
- SQL migrations
- `database/sql` or a suitable PostgreSQL driver
- Unit and integration tests

### Frontend
- Vue 3 / Nuxt or React / Next.js
- TypeScript preferred
- Tailwind CSS or plain CSS

### Development
- Git and GitHub
- Docker Compose is recommended for local development
- REST API documented with cURL examples or a Postman collection

## Product Scope

Keep the implementation limited to the technical test:
1. List seeded users.
2. Create, list, view, and update products, including stock.
3. Create orders containing one or more products.
4. Deduct stock atomically when creating an order.
5. Reject an order if any item has insufficient stock; no partial deduction is allowed.
6. List and view orders.
7. Cancel an active order and restore its stock exactly once.
8. Handle concurrent order creation safely.
9. Provide frontend loading, success, error, and disabled states.

Do not add authentication, payment, shipping, multi-warehouse, discount, or reporting features unless explicitly requested.

## Architecture & Code Quality

- Keep HTTP handlers/controllers thin.
- Put business rules in the service/use-case layer.
- Keep database queries in repositories or a clearly separated data-access layer.
- Validate request payloads at the API boundary and enforce critical invariants in the database/service layer.
- Use explicit types and meaningful names.
- Return consistent JSON response and error formats.
- Avoid unnecessary abstractions and premature generalization.
- Keep functions small and focused.
- Do not duplicate business rules between frontend and backend. The backend is authoritative.

## Data Integrity Rules

- Use a database transaction for order creation and cancellation.
- Lock relevant product rows or use atomic conditional stock updates to prevent overselling.
- Validate every requested item before committing any stock deduction.
- Ensure a product cannot have negative stock.
- Ensure cancellation changes the order status and restores stock in the same transaction.
- Make cancellation idempotent: only the transition from an active status to `CANCELLED` may restore stock.
- Handle duplicate product IDs in one order consistently (reject duplicates or aggregate quantities).
- Use a consistent lock order when locking multiple products to reduce deadlock risk.
- Store unit price on each order item so historical order totals do not change when a product price is updated.

## Frontend Guidelines

- Keep screens simple and task-focused.
- Show product name, price, and current stock.
- Prevent invalid quantities (zero, negative, non-integer).
- Disable submit/cancel actions while their requests are in flight.
- Show useful backend error messages, especially insufficient stock.
- Refresh or update product/order state after successful mutations without a full page reload.
- Do not assume a request succeeded until the API confirms it.
- Handle empty, loading, and error states.

## Security & Reliability

- Use environment variables for database credentials and API configuration.
- Do not commit `.env` files or secrets.
- Use parameterized SQL queries.
- Validate IDs, quantities, prices, and required fields.
- Apply request timeouts and graceful server shutdown where practical.
- Do not expose SQL errors or stack traces to clients.
- CORS should allow only the configured frontend origin in development.

## Responsive Design & Accessibility

- Support desktop and mobile widths.
- Use semantic HTML and correctly associated form labels.
- Ensure interactive controls are keyboard accessible.
- Provide visible focus states and sufficient text contrast.
- Use clear status labels and validation messages.

## Git Workflow

Use small, meaningful commits. Suggested milestones:
1. `chore: initialize project structure`
2. `feat(backend): add database schema and seed data`
3. `feat(backend): add user and product endpoints`
4. `feat(backend): implement transactional order creation`
5. `feat(backend): implement idempotent order cancellation`
6. `test(backend): cover stock and concurrency scenarios`
7. `feat(frontend): add product catalog and order form`
8. `feat(frontend): add order history and cancellation`
9. `feat(frontend): add product management form`
10. `docs: add setup and API documentation`

Do not combine unrelated milestones into one large commit.

## Definition of Done

A change is complete when:
- Its behavior matches the requirements in `docs/PRD.md`.
- Relevant tests pass.
- Error and loading states are handled where applicable.
- Documentation or examples are updated when the API or setup changes.
- No secrets or generated build artifacts are committed.

Before submitting, verify:
- Backend starts and connects to PostgreSQL.
- Migrations and seed data run successfully.
- Frontend starts and can call the backend.
- Order creation and cancellation preserve stock integrity.
- README setup instructions work from a clean checkout.

<!-- antislop:start -->
## antislop
For UI, copy, people, mobile layout, code comments, or a pixel clone from a reference, read these installed skill files directly (use these paths even if a same-named global skill exists):
- Core filter, UI, copy, or code comments: `antislop`: `.agents/skills/antislop/SKILL.md`
- UI / visual: `antislop-ui`: `.agents/skills/antislop-ui/SKILL.md`
- Copy & text: `antislop-copywriting`: `.agents/skills/antislop-copywriting/SKILL.md`
- People: `antislop-human`: `.agents/skills/antislop-human/SKILL.md`
- Mobile / responsive: `antislop-layoutmobile`: `.agents/skills/antislop-layoutmobile/SKILL.md`
Before starting UI, web, copy, or code comment work, follow the core's "Two Usage Modes" section in strict order: explicit session instruction first, then global preference, then ask. A session instruction always wins. For a resolved mode, say `antislop active: <mode> (session override).` or `antislop active: <mode> (global preference).` once before presenting findings or making edits, using the actual mode and source. Acknowledging the user's request without naming the source does not replace this notice. For a task with no UI, copy, interface, or comment surface, do not load or apply antislop and do not ask the mode question.
Only an explicit choice of antislop during or after selects a session mode. A request to review, audit, or avoid file edits does not select a mode; read the global preference in that case. Another skill's mode does not select antislop's mode.
If the mode is unresolved, ask during/after and end the response; wait for the answer before any UI review, planning, or concept. For read-only tasks, put the active-mode notice only at the start of the final answer, never in progress messages. For editing tasks, announce before the first edit and omit it from the final answer.
To update antislop later: `npx antislop-ai --update`, or run `npx antislop-ai` and pick Overwrite them.
<!-- antislop:end -->
