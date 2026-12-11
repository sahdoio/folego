# Tasks: Autenticação de usuários (cadastro, login e sessão)

**Input**: Design documents from `/specs/001-user-auth/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/auth-api.md

**Tests**: testes do Service (constitution, princípio V) + roteiro do quickstart.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: pode rodar em paralelo (arquivos diferentes, sem dependência)
- **[Story]**: user story (US1, US2, US3)

## Phase 1: Setup

- [x] T001 Script de desenvolvimento Docker (start/stop/logs/test/lint) em `folego.sh` (raiz do repositório)
- [x] T002 [P] `.gitignore` do projeto (`*.sqlite`, `*.lock*`, `vendor/`)
- [x] T003 Boot do projeto em `Folego.Project.php`: migra/semeia, política de sessão (30 dias, HttpOnly, Lax, Secure sob HTTPS), stack REST sem CSRF + `Problems`

## Phase 2: Foundational (bloqueia todas as stories)

- [x] T004 Migration da tabela `users` em `database/migrations/20261210000000_create_users.php`
- [x] T005 [P] Entidade `Models/User.php`
- [x] T006 [P] Exceções do domínio em `Services/Failures/` (`Failure`, `Invalid`, `Duplicate`, `Unauthorized`)
- [x] T007 [P] `Repositories/Users.php` — `find(id)`, `name(id, name)`
- [x] T008 [P] `Resources/Users.php` — transformação pública (sem senha)
- [x] T009 [P] `Middlewares/RequireJSON.php` — 415 para escrita sem JSON
- [x] T010 `Controllers/Controller.php` — base: `enter()`, `leave()`, `identify()`, tradução Failure → Problem
- [x] T011 Router: `router/router.index.php` + `router/routes/API.routes.php` (fallback 404 problem)
- [x] T012 Registro da suíte em `tests/autoboot.php` + `tests/services/autoboot.php`

**Checkpoint**: servidor sobe e `GET /api/qualquer` responde 404 problem+json.

## Phase 3: User Story 1 — Criar conta (P1) 🎯 MVP

- [x] T013 [US1] Teste: cadastro válido, e-mail normalizado, duplicado, validação — `tests/services/1.1-register.Test.php`
- [x] T014 [US1] `Services/Authentication::register()` — validação, `Security\Users::enroll()`, nome via Repository
- [x] T015 [US1] `Controllers/Users::create()` — chama o Service, inicia sessão, 201
- [x] T016 [US1] Rota `POST /api/users` com `RequireJSON` + `Throttle(RateLimit)` (5/600 s); `Middlewares/Throttle.php` devolve o 429 do RateLimit como problem+json

**Checkpoint**: passos US1 do quickstart passam.

## Phase 4: User Story 2 — Entrar e sair (P1)

- [x] T017 [US2] Teste: login certo, senha errada, e-mail inexistente (mesma falha) — `tests/services/1.2-login.Test.php`
- [x] T018 [US2] `Services/Authentication::login()` — `Security\Users::verify()` (tempo uniforme)
- [x] T019 [US2] `Controllers/Sessions::create()` e `delete()`
- [x] T020 [US2] Rotas `POST`/`DELETE /api/session` com `RequireJSON`; `RateLimit` (5/60 s) no POST
- [x] T021 [P] [US2] Seeder da conta demo `database/seeders/users.php` (só cria se não existir)

**Checkpoint**: passos US2 do quickstart passam (inclui 429).

## Phase 5: User Story 3 — Quem está conectado (P2)

- [x] T022 [US3] `Services/Authentication::find()` + `Controllers/Sessions::show()` (401 sem sessão/conta removida)
- [x] T023 [US3] Rota `GET /api/session`

## Phase 6: Polish

- [x] T024 `bootgly lint check` limpo
- [x] T025 Executar o quickstart completo e conferir hash argon2id no banco (SC-003)
- [x] T026 Atualizar documento do projeto no Notion

## Dependencies

Setup → Foundational → US1 → US2 → US3 → Polish. Dentro de Foundational, T005–T009 em paralelo.
US2 e US3 dependem do Service criado em US1 (mesmo arquivo), por isso são sequenciais.
