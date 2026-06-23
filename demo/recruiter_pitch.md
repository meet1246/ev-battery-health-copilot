# Recruiter Pitch

## 30-second explanation

EV Battery Health Copilot is a full-stack AI agent for electric-vehicle battery
data. You upload battery telemetry as a CSV, and a Go backend validates it,
calculates a battery health score, degradation risk, and thermal/charging/SOC
stress, then explains the results in plain language through an LLM agent — all in
a polished React dashboard with charts, risk factors, saved reports, and a
follow-up Q&A chat. It runs with no API key thanks to a deterministic mock agent.

## 60-second explanation

EVs are software-defined vehicles, and battery longevity drives their cost and
resale value. This project models the analytics an automaker or fleet operator
would run over automotive telemetry.

The **Go backend** owns all the computation: it parses and validates a telemetry
CSV, then a deterministic analysis engine computes aggregate metrics, three stress
scores (thermal, charging, SOC), a 0–100 battery health score with tiered
penalties, a risk level, and an educational degradation estimate. A separate risk
engine turns those numbers into human-readable risk factors with evidence and
recommendations.

An **LLM agent** then explains the structured analysis in plain language and
answers follow-up questions — strictly grounded in the computed data, with an
OpenAI path and a deterministic mock fallback so it always works. Results, charts,
risk factors, and the AI report appear in a **React + TypeScript dashboard**, and
analyses can be saved to **SQLite** and revisited on a reports page.

It's built for clarity and reliability: a standardized error contract, structured
logging, and 49 automated tests.

## Technical explanation

- **Backend (Go + Gin):** modular `internal/` packages — `parser` (CSV + validation),
  `analyzer` (metrics, stress, health, risk), `risk` (deterministic risk factors),
  `agent` (LLM report + Q&A with OpenAI/mock), `storage` (SQLite via pure-Go
  `modernc.org/sqlite`). Standardized `{success, error, details}` errors, slog
  logging, graceful startup/shutdown, 5 MB upload cap, env-based CORS.
- **AI design:** the LLM never computes scores — the Go engine does. The agent
  receives structured JSON under a strict prompt (no invented numbers, mandatory
  disclaimer) and falls back to a deterministic mock on any failure.
- **Frontend (React + Vite + TS):** typed API clients, Tailwind UI, Recharts
  visualizations (code-split), React Router, and clear loading/empty/error states.
- **Testing:** 49 Go tests across parser, analyzer, risk, agent, ask, storage, and
  API — hermetic (mock agent, HTTP stub, temp SQLite), no network or keys needed.

## Resume bullets

- Built a full-stack **EV battery telemetry analysis platform** using **Go, React, TypeScript, and an LLM agent**.
- Designed a **Go-based analysis engine** to calculate battery health, degradation risk, thermal stress, charging stress, and SOC stress from CSV telemetry.
- Implemented an **explainable AI report generator** that converts structured battery analytics into practical maintenance recommendations, with a deterministic mock fallback so it runs without an API key.
- Built a **React dashboard** with telemetry charts, risk-factor explanations, saved reports (SQLite), and follow-up AI Q&A.
- Hardened the service with a **standardized error contract, structured logging, and 49 automated tests**.

## Interview talking points

- **Why split deterministic scoring from the LLM?** Trust and testability — scores
  are reproducible and unit-tested; the LLM only explains, so it can't hallucinate
  numbers. The strict prompt + mock fallback make it robust and demoable offline.
- **Why a mock agent?** The product must work with zero setup and survive API
  outages; the mock is deterministic, grounded in the same data, and keeps the
  analyze endpoint from ever failing because of the LLM.
- **Why pure-Go SQLite?** `modernc.org/sqlite` needs no CGO / C compiler, so the
  project builds anywhere (notably Windows) and stays easy to run.
- **How is it kept reliable?** One standardized error envelope across every
  endpoint, structured logging of key events (never secrets), input validation
  with row-specific messages, and a hermetic test suite.
- **What would you build next?** Containerized deploy, user accounts + history,
  report comparison, and streaming LLM responses.
- **Scope honesty:** synthetic telemetry, educational scoring — explicitly *not*
  manufacturer-certified, which mirrors how you'd frame a prototype to stakeholders.
