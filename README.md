# Go Supabase API

A simple HTTP API built in Go that serves data from Supabase.

## Endpoints
- `GET /health` — returns status ok
- `GET /details` — fetches a record from Supabase

## Setup
1. Copy `.env.example` to `.env` and fill in your credentials
2. Run: `go run main.go`