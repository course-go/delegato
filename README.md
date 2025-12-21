# Delegato

Delegato is a simple service that exposes a simple REST API for forwarding LLM
requests to Gemini and stores client requests and their generated responses
into a PostgreSQL database.

Delegato is a demo application primarily used for demonstrating application
deployment and external services setup.

## Architecture

![Delegato architecture](./assets/architecture.svg)

## Packages

The application uses:

- [go-genai](google.golang.org/genai) Google SDK for integrating with Gemini
- [pgx](github.com/jackc/pgx/v5) PostgreSQL driver for database access
