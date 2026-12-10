# Data Model: Autenticação de usuários

## Tabela `users`

| Coluna | Tipo | Regras |
|--------|------|--------|
| `id` | BIGINT, PK, autoincremento | — |
| `name` | VARCHAR(120), NOT NULL, default `''` | 1–120 caracteres após `trim` (validado no Service) |
| `email` | VARCHAR(254), NOT NULL, **UNIQUE** | `trim` + minúsculas antes de gravar/comparar; formato de e-mail válido |
| `password` | VARCHAR(255), NOT NULL | Somente hash argon2id (nome de coluna exigido pelo `Security\Users`) |
| `email_verified_at` | BIGINT, NULL | Epoch em segundos; sempre `NULL` nesta feature |
| `created_at` | TIMESTAMP, default `CURRENT_TIMESTAMP` | — |

Migration: `database/migrations/20261210000000_create_users.php`.

## Entidade `Models\User` (leitura)

Objeto somente-leitura devolvido pelo Repository e pelo Service:

- `id: int`
- `name: string`
- `email: string`
- `createdAt: string`

A senha nunca entra neste objeto.

## Sessão

Chave `identity` na `Session` do Bootgly, com o id do usuário (string). Criada no cadastro e no
login (após `regenerate()`), removida no logout (`flush()` + `regenerate()`).

## Validação (Service)

| Campo | Regras | Mensagem |
|-------|--------|----------|
| `name` | obrigatório, 1–120 | "Informe seu nome." / "O nome deve ter no máximo 120 caracteres." |
| `email` | obrigatório, e-mail válido | "Informe um e-mail válido." |
| `password` | obrigatório, ≥ 8 | "A senha deve ter pelo menos 8 caracteres." |
| `password_confirmation` | igual a `password` | "A confirmação não confere com a senha." |

## Seed de desenvolvimento

Conta `demo@treino.app` / `treino123`, nome "Conta Demo" — criada só se não existir.
