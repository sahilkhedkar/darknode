"""Small deterministic FastAPI application for the first project phase.

The intentional bug toggles make it possible to validate future capture, replay,
and diff features without depending on a third-party service.
"""

import os
import time
from datetime import UTC, datetime

from fastapi import FastAPI, HTTPException, Query

app = FastAPI(title="Traffic Replay Demo API", version="0.1.0")

BUG_MODE = os.getenv("DEMO_BUG_MODE", "none")

USERS = {
    1: {"id": 1, "name": "Ada Lovelace", "email": "ada@example.test", "active": True},
    2: {"id": 2, "name": "Grace Hopper", "email": "grace@example.test", "active": True},
}


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}


@app.get("/users/{user_id}")
def get_user(user_id: int) -> dict:
    user = USERS.get(user_id)
    if user is None:
        # Intentional bug 1: candidate may turn a normal not-found into a server error.
        if BUG_MODE == "status-change":
            raise RuntimeError("user lookup failed")
        raise HTTPException(status_code=404, detail="User not found")

    result = dict(user)

    # Intentional bug 2: a required response field disappears.
    if BUG_MODE != "missing-field":
        result["active"] = user["active"]

    # Intentional bug 3: a boolean changes type.
    if BUG_MODE == "type-change":
        result["active"] = str(result["active"]).lower()

    return result


@app.get("/users")
def list_users(limit: int = Query(default=10, ge=1, le=100)) -> dict:
    users = list(USERS.values())[:limit]
    # Intentional bug 4: candidate returns a wrong value for a stable field.
    if BUG_MODE == "value-change":
        users = [dict(user, name=f"User {user['id']}") for user in users]
    return {"items": users, "count": len(users)}


@app.get("/clock")
def clock() -> dict[str, str]:
    # This is expected noise, not a regression. The future noise filter should
    # discover that this field changes between two baseline replays.
    return {"now": datetime.now(UTC).isoformat()}


@app.get("/slow")
def slow() -> dict[str, str]:
    # Intentional bug 5: candidate latency regression.
    if BUG_MODE == "latency-change":
        time.sleep(0.15)
    return {"status": "ok"}
