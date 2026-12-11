# Quickstart: User authentication

Verification walkthrough for the feature (constitution, principle V). Every step must pass.

## Start the apps

From the repository root, with Go 1.26+, Node.js 20.9+ and Docker (see `SETUP.md`):

```bash
make go         # infra, dependencies, migrations, demo account, then API on :8090 + web app on :3030
make test       # go test ./...
make bruno      # the same flow through the Bruno collection
```

## `curl` walkthrough

```bash
API=http://localhost:3030/api
J='Content-Type: application/json'
rm -f /tmp/folego.jar

# US3 — no session → 401
curl -s -b /tmp/folego.jar $API/session

# US1 — sign up → 201 + cookie; email normalized
curl -s -c /tmp/folego.jar -H "$J" -d '{"name":"Ana","email":" Ana@Email.com ","password":"secret123","password_confirmation":"secret123"}' $API/users

# US3 — active session → 200 with Ana
curl -s -b /tmp/folego.jar $API/session

# US1 — duplicate → 409
curl -s -H "$J" -d '{"name":"Ana 2","email":"ana@email.com","password":"secret123","password_confirmation":"secret123"}' $API/users

# US1 — validation → 422 with errors per field (in Portuguese with Accept-Language: pt-BR)
curl -s -H "$J" -d '{"name":"","email":"x","password":"123","password_confirmation":"456"}' $API/users
curl -s -H "$J" -H 'Accept-Language: pt-BR' -d '{"name":"","email":"x","password":"123","password_confirmation":"456"}' $API/users

# A write that is not JSON → 415
curl -s -d 'email=a&password=b' $API/session

# US2 — sign out → 204; then GET /session → 401
curl -s -o /dev/null -w '%{http_code}\n' -b /tmp/folego.jar -c /tmp/folego.jar -X DELETE -H "$J" $API/session
curl -s -b /tmp/folego.jar $API/session

# US2 — right credentials → 200; wrong password and unknown email → the same 401
curl -s -c /tmp/folego.jar -H "$J" -d '{"email":"ana@email.com","password":"secret123"}' $API/session
curl -s -H "$J" -d '{"email":"ana@email.com","password":"wrong123"}' $API/session
curl -s -H "$J" -d '{"email":"nobody@email.com","password":"wrong123"}' $API/session

# US2 — rate limit: the 6th attempt within a minute → 429
for i in 1 2 3 4 5 6; do curl -s -o /dev/null -w '%{http_code} ' -H "$J" -d '{"email":"x@x.com","password":"12345678"}' $API/session; done; echo
```

## Demo account

`demo@folego.app` / `folego123`

## Check the password is not stored in plain text (SC-003)

```bash
docker exec folego-postgres psql -U folego -d folego -c "SELECT email, substr(password,1,10) FROM users;"
# → $argon2id$...
```
