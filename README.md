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
```

Then run:

```bash
go run ./cmd/api
```

## API

- `GET /api/quiz/questions`
- `POST /api/quiz/submissions`

Submitting needs a bearer token from the auth API. A user whose
`users.suspended_at` is set gets `403 {"code":"account_suspended"}`. The
response carries the total and the points of each ODS; the account keeps no
record of the quiz, so there is no history to read later.

Options 1 to 4 of each question are worth 100 to 400 points, and more points
always mean a better situation, so in questions 16, 18, 21 and 22, where the
best answer comes first, the scale runs backwards. Option 5, such as "Não sei
responder", is worth 0.

Submit payload:

```json
{
  "answers": [
    { "question_id": "uuid", "answer_option_id": "uuid" }
  ]
}
```

The service also accepts a compact legacy-friendly payload:

```json
{ "answers": [1, 2, 3, 4] }
```

## Anonymous storage

The answers never carry the account, the exact time, or a place shared by
fewer than 5 active accounts:

- Each submission goes to `quiz_pending_responses` with the month and the
  account's city and UF. The city is kept only when at least 5 active accounts
  share it, the UF only when at least 5 share it, and otherwise no place.
- Once 5 submissions are waiting, the same transaction moves all of them to
  `quiz_responses` and `quiz_response_answers` in random order and with new
  ids, and empties the queue. A row's transaction id or position then points to
  a group of 5, not to a person.
- The service never writes to `users`.
