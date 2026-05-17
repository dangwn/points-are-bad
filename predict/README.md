# Predict Service

Streamlit dashboard for football score prediction.

## Runtime Data Source

- Team strength data is loaded from the Go API (`/admin/teams`), backed by the database `teams` table.
- The dashboard no longer uses CSV as its runtime data source.
- `predict/data/teams.csv` is intentionally kept in the repository for compatibility/reference.

## Authentication

- The dashboard requires admin login in-app.
- Login calls `/auth/login` and uses the returned `access_token` for `/admin/teams` requests.

## Refresh Flow

- The `teams` table may be empty at startup.
- Use **Refresh team data** after teams are created/uploaded.
- Refresh rebuilds `XGProvider` and `Predictor` from current API data and clears predictor cache state.

## Configuration

- `PREDICT_API_BASE_URL` (default: `http://localhost:8000`)
  - Local docker compose sets this to `http://points-are-bad:8000`.
