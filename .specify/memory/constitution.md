<!--
Sync Impact Report
- Version: (template) → 1.0.0
- Princípios adicionados: I–VI (todos novos)
- Seções adicionadas: Restrições técnicas, Fluxo de desenvolvimento, Governança
- Templates: plan-template.md ✅ (Constitution Check lê estes princípios) · spec-template.md ✅ · tasks-template.md ✅
- TODOs pendentes: nenhum
-->

# Fôlego Constitution

## Core Principles

### I. Spec antes do código (Spec-Driven Development)

Toda funcionalidade nasce de uma spec em `specs/NNN-nome/` (spec → plan → tasks → implement),
gerada com o GitHub Spec Kit. Código sem spec correspondente não entra. Mudanças de comportamento
começam atualizando a spec; o código segue a spec, nunca o contrário.

### II. Arquitetura em camadas (NON-NEGOTIABLE)

O fluxo de uma requisição é sempre: **Rota → Controller → Service → Repository/Store → Banco**.

- **Controller** (`Controllers/`): só HTTP — lê a entrada, chama um Service, devolve a resposta.
  Sem SQL, sem regra de negócio.
- **Service** (`Services/`): regras de negócio e orquestração. Não conhece Request/Response;
  recebe e devolve tipos simples ou objetos do domínio, e sinaliza falhas com exceções do domínio.
- **Repository/Store** (`Repositories/` ou stores do framework): único lugar que fala com o banco.
- Uma camada só chama a camada imediatamente abaixo.

### III. Framework nativo primeiro

Usar o que o Bootgly já entrega (Router, Session, `Security\Users`, `Password`, Validation,
RateLimit, migrations) antes de qualquer dependência. Uma biblioteca Composer só entra com
justificativa escrita no `research.md` da feature (o que o framework não cobre e por que a lib é
a opção mais madura).

### IV. Segurança por padrão

- Senhas: argon2id, nunca armazenadas nem logadas em texto.
- Falhas de login são uniformes ("credenciais inválidas"), sem revelar se o e-mail existe.
- ID de sessão é regenerado em login e logout; cookie HttpOnly + SameSite=Lax (+ Secure sob HTTPS).
- Endpoints sensíveis (login, cadastro) têm rate limit.
- Erros da API seguem `application/problem+json` e nunca expõem detalhes internos.

### V. Testável e verificável

Cada user story é testável de forma independente. Services têm testes com a suíte de testes do
Bootgly (`bootgly test`) usando banco SQLite em memória; cada endpoint tem um roteiro `curl` no
`quickstart.md` que precisa passar antes de a feature ser dada como pronta.

### VI. Simplicidade (YAGNI)

Começar pelo menor fluxo que entrega valor. Nada de abstrações, interfaces ou camadas extras
"para o futuro"; complexidade adicional precisa estar justificada na tabela de Complexity Tracking
do plano.

## Restrições técnicas

- PHP 8.4 + Bootgly 1.4 (plataforma Web: `Web\App`, `Web\API`); estilo e lint do Bootgly
  (`bootgly lint check`).
- Servidor HTTP do Bootgly roda em Linux; no desenvolvimento local (macOS) via Docker com a imagem
  oficial `bootgly/bootgly.kit` fixada por tag.
- Banco: SQLite no MVP (1 worker); o schema é versionado apenas por migrations.
- API REST em JSON; textos voltados ao usuário em português (pt-BR).

## Fluxo de desenvolvimento

1. `/speckit-specify` → `/speckit-clarify` (quando houver ambiguidade) → `/speckit-plan` →
   `/speckit-tasks` → `/speckit-implement`.
2. Antes de concluir: testes passando, roteiro do `quickstart.md` executado, lint limpo.
3. Decisões relevantes também são registradas no documento do projeto no Notion.

## Governance

Esta constitution prevalece sobre outras práticas do projeto. Alterações exigem: descrição da
mudança, incremento de versão (MAJOR: remove/redefine princípio; MINOR: novo princípio ou seção;
PATCH: redação) e revisão dos templates afetados. Todo `plan.md` passa pelo Constitution Check.

**Version**: 1.0.0 | **Ratified**: 2026-12-10 | **Last Amended**: 2026-12-10
