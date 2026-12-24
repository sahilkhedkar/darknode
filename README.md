# Traffic Replay Tool

Traffic Replay Tool records redacted HTTP traffic and compares how an old and candidate version of an API respond to the same requests.

## Current status

Phase 0 is in progress. This repository currently contains the project scaffold and a demo FastAPI application with deterministic regression fixtures. Capture, replay, diffing, and CI integration will be added in later phases.

## Requirements

- Python 3.11+
- Docker and Docker Compose (for the Postgres-backed demo)

## Run the demo API

```bash
python -m venv .venv
source .venv/bin/activate
pip install -e '.[dev]'
uvicorn demo_api.main:app --reload
```

Then open `http://127.0.0.1:8000/docs` or try:

```bash
curl http://127.0.0.1:8000/health
curl http://127.0.0.1:8000/users/1
```

## Run tests

```bash
pytest
ruff check .
```

## Project documents

- [Project roadmap](PROJECT_ROADMAP.md)
- [Phase 0 decision log](docs/DECISIONS.md)
- [Demo bug manifest](demo_api/BUGS.md)

## Safety boundary

The first release supports only read-only `GET` traffic. Replay must use isolated local services with outbound network access disabled by default. No production traffic or secrets should be connected to this repository.
