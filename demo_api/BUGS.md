# Demo regression manifest

Set `DEMO_BUG_MODE` before starting the Go demo API to activate one intentional behavior change. The baseline uses `DEMO_BUG_MODE=none`.

| ID | Mode | Request | Expected difference |
|---|---|---|---|
| BUG-001 | `status-change` | `GET /users/999` | `404` becomes a server error |
| BUG-002 | `missing-field` | `GET /users/1` | `active` is missing |
| BUG-003 | `type-change` | `GET /users/1` | `active` changes from boolean to string |
| BUG-004 | `value-change` | `GET /users?limit=2` | User names change |
| BUG-005 | `latency-change` | `GET /slow` | Response becomes materially slower |

`GET /clock` is an intentional noise fixture: its `now` value changes on every request and should be ignored after baseline A/B noise analysis.
