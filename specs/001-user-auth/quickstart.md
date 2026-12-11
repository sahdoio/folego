# Quickstart: Autenticação de usuários

Roteiro de verificação da feature (constitution, princípio V). Todos os passos devem passar.

## Subir o servidor

Da raiz do repositório (`~/Workspace/folego`), em Docker — o servidor HTTP do Bootgly precisa de Linux:

```bash
./folego.sh start      # sobe em http://localhost:8090 (migra e cria a conta demo)
./folego.sh logs       # acompanha o log
./folego.sh test       # roda a suíte de testes do projeto
./folego.sh stop
```

## Roteiro `curl`

```bash
API=http://localhost:8090/api
J='Content-Type: application/json'
rm -f /tmp/folego.jar

# US3 — sem sessão → 401
curl -s -b /tmp/folego.jar $API/session

# US1 — cadastro → 201 + cookie; e-mail normalizado
curl -s -c /tmp/folego.jar -H "$J" -d '{"name":"Ana","email":" Ana@Email.com ","password":"segredo123","password_confirmation":"segredo123"}' $API/users

# US3 — sessão ativa → 200 com a Ana
curl -s -b /tmp/folego.jar $API/session

# US1 — duplicado → 409
curl -s -H "$J" -d '{"name":"Ana 2","email":"ana@email.com","password":"segredo123","password_confirmation":"segredo123"}' $API/users

# US1 — validação → 422 com errors por campo
curl -s -H "$J" -d '{"name":"","email":"x","password":"123","password_confirmation":"456"}' $API/users

# Escrita sem JSON → 415
curl -s -d 'email=a&password=b' $API/session

# US2 — logout → 204; depois GET /session → 401
curl -s -o /dev/null -w '%{http_code}\n' -b /tmp/folego.jar -c /tmp/folego.jar -X DELETE -H "$J" $API/session
curl -s -b /tmp/folego.jar $API/session

# US2 — login certo → 200; senha errada e e-mail inexistente → mesmo 401
curl -s -c /tmp/folego.jar -H "$J" -d '{"email":"ana@email.com","password":"segredo123"}' $API/session
curl -s -H "$J" -d '{"email":"ana@email.com","password":"errada123"}' $API/session
curl -s -H "$J" -d '{"email":"ninguem@email.com","password":"errada123"}' $API/session

# US2 — rate limit: a 6ª tentativa no mesmo minuto → 429
for i in 1 2 3 4 5 6; do curl -s -o /dev/null -w '%{http_code} ' -H "$J" -d '{"email":"x@x.com","password":"12345678"}' $API/session; done; echo
```

## Conta de demonstração

`demo@folego.app` / `folego123`

## Conferir que a senha não está em texto (SC-003)

```bash
sqlite3 database/folego.sqlite "SELECT email, substr(password,1,10) FROM users;"
# → $argon2id$...
```
