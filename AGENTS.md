# Fôlego — guia para agentes

App para personal trainers e alunos, feito com o framework **Bootgly 1.4.14** (PHP 8.4) e
desenvolvido com **Spec-Driven Development** (GitHub Spec Kit: `.specify/`, `specs/`, skills `speckit-*`).

## Rodando

O servidor HTTP do Bootgly precisa de Linux, então tudo roda em Docker (imagem `bootgly/bootgly.kit:1.4.14`):

- `./folego.sh start`: sobe em http://localhost:8090 (conta demo `demo@folego.app` / `folego123`)
- `./folego.sh test`, `./folego.sh lint`, `./folego.sh logs`, `./folego.sh sh`, `./folego.sh bootgly <args>`

O script monta este repositório em `/bootgly/projects/Folego` dentro do kit do container, junto com
`.bootgly/Bootgly.projects.php` (registro de projetos) e `.bootgly/bootgly.Lint.php` (regras do lint).

## Regras

- Constituição do projeto: `.specify/memory/constitution.md` (spec primeiro; camadas
  Route → Controller → Service → Repository; framework nativo primeiro; segurança por padrão).
- Regras do Bootgly copiadas do kit: `.agents/rules/` (guia em `.agents/BOOTGLY.md`) e skills
  `bootgly-*` em `.agents/skills/`. Nelas, `projects/<Name>/` é este repositório e o framework fica
  em `/bootgly` dentro do container.
- Definition of done: `./folego.sh test` e `./folego.sh lint` passando.

@.agents/rules/Architecture_principles.md
@.agents/rules/Coding_styles.md
@.agents/rules/Extensibility.md
@.agents/rules/Naming_conventions.md
@.agents/rules/Organizational_structures.md
@.agents/rules/Testing_guidelines.md
@.agents/rules/Workflow_pipelines.md
