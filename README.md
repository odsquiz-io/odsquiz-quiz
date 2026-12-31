# ODS Quiz API

Questionnaire microservice for ODS Quiz. It serves the individual quiz,
calculates the scores, and stores the answers anonymously for later BI
analysis.

## Run locally

```bash
cp .env.example .env.local
```

Set local values:

```dotenv
PORT=8082
JWTSecret=local-development-secret
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=your_local_user
DB_PASSWORD=your_local_password
DB_NAME=odsquiz
DB_SSLMODE=disable
AUTH_API_URL=http://127.0.0.1:8080
SERVICE_TOKEN=local-service-token
```

Then run:

```bash
go run ./cmd/api
```

## API

- `GET /api/quiz/form`: the current questionnaire, its edition, the profile
  questions (P1 to P8) and the questions grouped by block (A to E).
- `GET /api/quiz/questions`: the active questions, without the profile.
- `POST /api/quiz/submissions`

Submitting needs a bearer token from the auth API. A suspended account gets
`403 {"code":"account_suspended"}`. The
response carries the total and the points of each ODS answered; the account
keeps no record of the quiz, so there is no history to read later.

The service's database role owns the `quiz` schema and reaches no other. On a
submission it asks the auth service, at `AUTH_API_URL` with the shared
`SERVICE_TOKEN`, only for the account's UF, city and suspension.

The admin service reads the quiz metrics on `POST /internal/metrics/overview`,
`/timeseries`, `/ods`, `/questions`, `/responses`, `/profile` and `/places`,
with the same token in the `X-Service-Token` header. The Cloudflare Worker
never forwards these paths.

## Questionnaire

The 2026 edition has 34 questions in five blocks and covers goals 1 to 18,
including goal 18, Brazil's national goal of ethnic-racial equality. The
questions live in `internal/seed`, and the blocks and profile questions in
`internal/questionnaire`. Options 1 to 4 of each question go from the worst
situation to the best and are worth 100 to 400 points; option 5, such as "Não
sei ou prefiro não responder", is worth 0.

Every question is optional, but a submission needs at least one answer
(`incomplete_quiz`). Profile values must be ones the form offers, and the
neighbourhood is free text of up to 100 characters (`invalid_profile`).

Submit payload:

```json
{
  "answers": [
    { "question_id": "uuid", "answer_option_id": "uuid" }
  ],
  "profile": {
    "municipality": "Niterói",
    "neighborhood": "Icaraí",
    "area": "urban",
    "age_band": "18_to_29",
    "education": "higher_complete",
    "household_size": "3",
    "gender": "woman",
    "race": "brown"
  }
}
```

Profile fields left out, empty or `null` are stored as not answered. The
service also accepts a compact legacy-friendly payload, by question number:

```json
{ "answers": [1, 2, 3, 4] }
```

### Editions

Questions and responses carry an `edition`. The 22 questions of the 2022
questionnaire and the responses given to them stay in the database as edition
2022, with the questions inactive; only the current edition is active. On
start, the service drops the old unique question number and the 1 to 17 goal
check, which `AutoMigrate` cannot change, then migrates and seeds the current
edition. `odsquiz-database` has the same changes as a versioned migration.

## Anonymous storage

The stored answers carry neither the account nor the exact time:

- Each submission goes straight to `quiz_responses` and
  `quiz_response_answers`, with new ids, the edition, the month of the
  submission and the account's city and UF.
- The profile answers the person gives (municipality, neighbourhood, area, age
  band, education, household size, gender and race) are stored in the same
  row.
- The service cannot read or write the accounts, and never tells the auth
  service what was answered.
- Rows are written when the quiz is sent, so the database's own write order
  still tells roughly when each one arrived; the columns keep only the month.
