# mux-mongo-api

A small Go HTTP service for user registration and login, storing users in MongoDB. I wrote it
to learn gorilla/mux and the official Mongo driver on something real rather than a tutorial.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `POST` | `/api/auth/register` | Create a user, password hashed with bcrypt |
| `POST` | `/api/auth/login` | Return a bearer token |
| `GET` | `/api/auth/me` | The caller behind a valid token |

Register and login are public. `/me` sits behind the token middleware.

## Layout

```
main.go                        wiring: database check, router, listener
src/configs/                   environment loading and the Mongo client
src/controller/authController  register, login and the token-guarded profile handler
src/middleware/                bearer token check, JSON error responses
src/model/                     user, address, log, reset token and response shapes
src/router/                    route registration
```

## Run

Go 1.21 or newer and a MongoDB instance.

```bash
cp .env.example .env    # SERVER_KEY, MONGOURI, MONGODB, PORT
go mod tidy
go run .
```

## Security fix worth calling out

The repository used to contain a committed `.env` with a live database URI, including the
username and password of a replica set. That file is untracked now and `.gitignore` covers
it, but untracking is not deleting: the values are still in the git history and in every
clone made before this commit. If those credentials are real, rotate them and check the
database for logins you did not make.

The same `.env` also held the token signing key. Rotating it invalidates every token that
was issued with it, which is the point.

## Bugs fixed in this pass

- `CheckToken` was applied to the whole `/api/auth` subrouter, so register and login required
  a token that a new caller cannot have. The middleware now covers only `/me`.
- `LoginUser` read `ctx.Value("auth")` and dereferenced it. On the login route that value is
  nil, so every login panicked. Removed, and the handler registers a user first and reads the
  caller from the context only on the protected route.
- a wrong email and a wrong password returned different messages, which told an attacker
  which addresses exist. Both now return the same 401.
- the password field is `json:"-"`, so it can no longer be serialised into a response.
- `claims["id"].(string)` was an unchecked type assertion and panicked on a token without an
  id. It is checked, and a token without a subject is rejected.
- token middleware answers 401 with a `WWW-Authenticate: Bearer` header instead of a 400.
- `HandleandleServerError` is `HandleServerError`, and the JSON writer is shared.

## Notes

- `gin` is not involved despite the module name in go.mod dependencies; the router is
  gorilla/mux.
- The JWT library moved from the abandoned `dgrijalva/jwt-go` to `golang-jwt/jwt/v4`. Run
  `go mod tidy` once, which also drops the unused dependencies the original go.mod carried.
- There are no tests yet. The handlers are thin, but the token middleware and the password
  helpers are pure functions and are the two places worth covering first.
- The database is assumed to be reachable at start. A failed connection is logged and the
  process exits rather than serving requests that cannot work.
