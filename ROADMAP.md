# Finance Manager: roadmap

This file is the current development route. The rule is simple: finish one
small vertical slice, check it manually, commit it, then take the next slice.
Do not try to build the whole product in one pass.

## Current checkpoint

- [ ] Make the project compile again: `HomeRepository` is still called
  `Repository` in `internal/home/handler.go`.
- [ ] Run `templ generate` after changing `.templ` files.
- [ ] Run `go test ./cmd ./configs ./pkg/... ./internal/...` before a commit.
- [ ] Start the app and make sure `/loginPage` and `/` open.

## Stage 1: foundation

Goal: the app starts predictably and connects to its own database.

- [ ] Leave one database approach: GORM for now. Do not use the old pgx pool
  at the same time.
- [ ] Keep configuration in `.env`; document required variables in `.env.example`.
- [ ] Keep database data outside the source tree or move the Compose storage
  to a named Docker volume, so `go test ./...` can scan the project cleanly.
- [ ] Make the migration command reliable: connect to the configured database,
  migrate `User`, and return errors clearly.
- [ ] Verify with Postgres Explorer that the `users` table appears in
  `fin_manager` on port `5543`.

Commit idea: `chore: configure local postgres database`

## Stage 2: users and session authentication

Goal: a person can create an account, sign in, stay signed in, and sign out.

- [ ] Add `GET /registerPage` and `POST /register`.
- [ ] Validate name, email, and password on the server.
- [ ] Hash passwords with bcrypt before saving them. Never store or log a raw
  password.
- [ ] Implement login through `AuthService` and `UserRepository`.
- [ ] Put only the user ID in the session, not the email/password pair.
- [ ] Add an auth middleware: it reads the session and loads the current user.
- [ ] Protect `/`; unauthenticated users should be redirected to `/loginPage`.
- [ ] Make the menu display the current user's email safely.
- [ ] Make logout clear the session.

Manual scenario:

1. Register a new user.
2. Log in with the account.
3. Refresh `/` and confirm the session remains.
4. Log out.
5. Try opening `/` and confirm the redirect to login.

Commit ideas:

- `feat(auth): add user registration`
- `feat(auth): add session login and logout`
- `feat(auth): protect home page with middleware`

## Stage 3: finance domain, first vertical slice

Goal: the logged-in user can record and see their own transactions.

- [ ] Decide the first minimal transaction fields: amount, type (income or
  expense), category, date, note.
- [ ] Create the GORM model and migration.
- [ ] Add a page/form to create a transaction.
- [ ] Save transactions only for the current user.
- [ ] Show the current user's transaction list on the home page.
- [ ] Add simple total income, total expense, and current balance.

Manual scenario: create two incomes and two expenses, refresh the page, then
check that the totals match and another account cannot see them.

Commit ideas:

- `feat(transactions): add transaction model`
- `feat(transactions): create transactions for current user`
- `feat(home): show transaction balance summary`

## Stage 4: make the app pleasant to use

Goal: the basic workflow feels like a finance manager, not a database form.

- [ ] Edit and delete a transaction.
- [ ] Filter by date, category, and income/expense type.
- [ ] Add categories owned by a user, with a small default set.
- [ ] Add empty, loading, and form-error states.
- [ ] Polish the main page around quick entry and readable totals.

## Stage 5: reliability and learning depth

Goal: learn the engineering pieces once the core product exists.

- [ ] Add a few focused tests for the important rules: password hashing,
  registration validation, login failure, and user data isolation.
- [ ] Add structured errors and useful logs without passwords or tokens.
- [ ] Add database migrations with versions if AutoMigrate stops being enough.
- [ ] Write a short README: start commands, env variables, ports, and project
  structure.
- [ ] Add JWT only when you have a concrete client/API use case. The browser
  app with server-rendered pages can keep sessions.

## Things intentionally postponed

- JWT and refresh tokens.
- Repository abstractions beyond the repositories you actually use.
- A microservice split.
- Complex budgeting, analytics, recurring payments, or notifications.
- Broad test coverage before the first working transaction flow.

## Working rhythm for each task

1. Write one small result you want: for example, "a registered user is saved
   with a hashed password".
2. Find the route, handler, service, repository, model, and template involved.
3. Change the smallest set of files that makes that result work.
4. Run formatter/generator/checks: `gofmt`, `templ generate` when needed, then
   `go test` for the touched packages.
5. Check the browser and database manually.
6. Make one focused commit.

When you get stuck, classify the failure first: browser/form, route/handler,
session, service, database, template, or generated code. Then inspect the
boundary between the last working layer and the first failing one.
