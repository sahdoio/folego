# Contrato da API: Autenticação

Base: `http://localhost:8090/api` · Corpo: JSON · Sessão: cookie `FOLEGOSID` (HttpOnly, SameSite=Lax).
Erros: `application/problem+json` (`type`, `title`, `status`, `detail`, e `errors` em validação).
Escritas (`POST`/`DELETE`) exigem `Content-Type: application/json`, senão **415**.

## Objeto `User`

```json
{ "id": 1, "name": "Ana", "email": "ana@email.com", "created_at": "2026-12-10 17:00:00" }
```

## `POST /api/users` — criar conta (US1)

Request:
```json
{ "name": "Ana", "email": "Ana@Email.com", "password": "segredo123", "password_confirmation": "segredo123" }
```

| Status | Quando | Corpo |
|--------|--------|-------|
| 201 | Conta criada; sessão iniciada (`Set-Cookie`) | `{ "user": User }` |
| 409 | E-mail já cadastrado | problem, `detail: "Este e-mail já está cadastrado."` |
| 415 | Corpo não é JSON | problem |
| 422 | Validação | problem, `errors: { "campo": ["mensagem"] }` |
| 429 | Mais de 5 cadastros em 10 min pela mesma origem | problem |

## `POST /api/session` — entrar (US2)

Request: `{ "email": "ana@email.com", "password": "segredo123" }`

| Status | Quando | Corpo |
|--------|--------|-------|
| 200 | Credenciais válidas; nova sessão (`Set-Cookie`) | `{ "user": User }` |
| 401 | E-mail inexistente **ou** senha errada | problem, `detail: "E-mail ou senha inválidos."` |
| 415 / 422 / 429 | Como acima (429: mais de 5 tentativas/min) | problem |

## `DELETE /api/session` — sair (US2)

Sem corpo obrigatório (`Content-Type: application/json` exigido). Sempre **204**, mesmo sem sessão.

## `GET /api/session` — quem está conectado (US3)

| Status | Quando | Corpo |
|--------|--------|-------|
| 200 | Há sessão e a conta existe | `{ "user": User }` |
| 401 | Sem sessão (ou conta removida) | problem, `detail: "Não autenticado."` |
