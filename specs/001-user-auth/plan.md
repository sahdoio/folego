# Implementation Plan: Autenticação de usuários (cadastro, login e sessão)

**Branch**: `001-user-auth` | **Date**: 2026-12-10 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-user-auth/spec.md`

## Summary

API JSON de autenticação por sessão/cookie: criar conta (`POST /api/users`), entrar/sair
(`POST`/`DELETE /api/session`) e consultar a conta conectada (`GET /api/session`). Construída em
camadas — Controller → Service → Repository/Store — sobre os componentes nativos do Bootgly
(`Security\Users`, `Security\Password` argon2id, `Session`, `RateLimit`, `Web\API\Problem`), sem
dependências Composer (ver [research.md](./research.md)).

## Technical Context

**Language/Version**: PHP 8.4

**Primary Dependencies**: Bootgly 1.4.14 (núcleo + plataforma Web: `Web\App`, `Web\API`)

**Storage**: SQLite (`database/folego.sqlite`), schema por migrations do Bootgly

**Testing**: suíte de testes do Bootgly (`bootgly test`) com SQLite em memória + roteiro `curl` do
[quickstart.md](./quickstart.md)

**Target Platform**: servidor Linux; local via Docker (`bootgly/bootgly.kit:1.4.14`)

**Project Type**: web-service (API REST JSON)

**Performance Goals**: < 1 s por requisição local (SC-004); hash argon2id domina o custo (~50–100 ms)

**Constraints**: 1 worker (SQLite); sessão de 30 dias; rate limit em login/cadastro

**Scale/Scope**: MVP — dezenas de usuários; 4 endpoints

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Princípio | Como o plano atende | Status |
|-----------|---------------------|--------|
| I. Spec antes do código | spec → plan → tasks em `specs/001-user-auth/` | ✅ |
| II. Camadas | Rotas → `Controllers/Users`, `Controllers/Sessions` → `Services/Authentication` → `Repositories/Users` + `Security\Users` (store) | ✅ |
| III. Framework nativo | Zero libs Composer; justificativa em research R1 | ✅ |
| IV. Segurança | argon2id, falha uniforme com tempo uniforme, `regenerate()`, RateLimit, problem+json, JSON-only nas escritas | ✅ |
| V. Testável | Testes do Service em SQLite memória + quickstart `curl` | ✅ |
| VI. Simplicidade | Sem papéis, sem tokens, sem e-mail; 1 Service, 1 Repository | ✅ |

Re-check pós-design: ✅ sem violações (Complexity Tracking vazio).

## Project Structure

### Documentation (this feature)

```text
specs/001-user-auth/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/auth-api.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (projeto Bootgly, raiz do repositório; montado em `projects/Folego/` no kit do container)

```text
Folego.Project.php                 # boot: migra/semeia, política de sessão, Web\App
configs/database/database.Config.php
database/
├── migrations/20261210000000_create_users.php
└── seeders/users.php              # conta demo (só cria se não existir)
router/
├── router.index.php               # ['API']
└── routes/API.routes.php          # rotas → controllers (+ RateLimit, RequireJSON)
Middlewares/
├── RequireJSON.php                # 415 para escrita sem application/json
└── Throttle.php                   # RateLimit do Bootgly com 429 em problem+json
Controllers/                       # camada HTTP
├── Controller.php                 # base: sessão (entrar/sair/identidade) + tradução de falhas
├── Users.php                      # create  → POST /api/users
└── Sessions.php                   # show/create/delete → GET|POST|DELETE /api/session
Services/                          # regras de negócio (sem Request/Response)
├── Authentication.php             # register(), login(), find()
└── Failures/                      # exceções do domínio
    ├── Failure.php
    ├── Invalid.php                # validação (errors por campo)
    ├── Duplicate.php              # e-mail já cadastrado
    └── Unauthorized.php           # credenciais inválidas
Repositories/Users.php             # SQL de perfil: find(), name()
Models/User.php                    # entidade somente-leitura
Resources/Users.php                # transforma User → JSON público
tests/
├── autoboot.php                   # registra tests/services/
└── services/                      # testes do Service (SQLite em memória)
```

**Structure Decision**: projeto único do Bootgly; namespace `Folego\` = caminho do projeto.
A pasta de cada camada deixa a dependência explícita: `Controllers` → `Services` →
`Repositories`/store do framework. Na raiz, `folego.sh` encapsula os
comandos Docker.

## Complexity Tracking

Sem violações.
