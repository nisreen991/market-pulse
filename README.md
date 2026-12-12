# MarketPulse

MarketPulse is an Angular + Go prototype for concise briefings on social updates from executives at NSE- and BSE-listed companies.

> **Preview data only:** the included profiles and summaries are fictional examples to demonstrate the interface. The app does not connect to social networks, verify posts, or provide investment advice.

## Run locally

Requirements: Go 1.22+ and Node.js 22.12+.

Start the API in one terminal:

```bash
cd api
go run ./cmd/server
```

Start the Angular app in another terminal:

```bash
cd web
npm install
npm start
```

Open the URL printed by Angular (usually http://localhost:4200). The development proxy forwards `/api` requests to the Go server on port 8080.

## API

- `GET /api/healthz` — health check
- `GET /api/updates` — illustrative executive briefing data

Run the API tests with `cd api && go test ./...` and build the frontend with `cd web && npm run build`.

Live social data and AI-generated summaries are not configured. Integrating them requires permitted platform access, verified executive/profile mappings, and a summarization service.
