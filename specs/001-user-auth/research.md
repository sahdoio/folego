# Research: Autenticação de usuários

**Feature**: `001-user-auth` · **Date**: 2026-12-10

## R1. Biblioteca de autenticação: framework ou Composer?

**Decision**: usar o que o Bootgly já entrega — `Bootgly\API\Security\Users` (store de credenciais),
`Bootgly\API\Security\Password` (argon2id), a `Session` do servidor HTTP e o middleware `RateLimit`.
Nenhuma dependência Composer nesta feature.

**Rationale**:
- `Security\Users::enroll()` cria a credencial apoiado no índice único do e-mail (sem corrida
  ler-depois-gravar) e devolve `null` para duplicado (FR-004).
- `Security\Users::verify()` compara contra um hash "isca" quando o e-mail não existe, então o
  tempo de resposta é o mesmo para e-mail existente ou não (FR-007, SC-002), e faz rehash
  automático quando a política de hash muda.
- `Password` usa argon2id (memória 64 MiB, t=4) — recomendação atual do OWASP (FR-005).
- `Session` já tem `regenerate()` (FR-008), cookie HttpOnly e SameSite=Lax.
- É o mesmo stack do demo oficial `Demo/Auth`, mantido e testado pelo framework.
- Atende ao princípio III (framework nativo primeiro).

**Alternatives considered** (as libs PHP mais usadas e testadas do ecossistema):

| Lib | O que resolve | Por que não agora |
|-----|---------------|-------------------|
| `password_hash()` nativo do PHP | Hash argon2id/bcrypt | Já é o que `Security\Password` usa por baixo; usar direto perderia o tempo uniforme e o rehash do store |
| `symfony/password-hasher` | Hashers + migração de algoritmo | Duplica o `Security\Password`; puxa componentes Symfony |
| `firebase/php-jwt` / `lcobucci/jwt` | Tokens JWT | Só fazem sentido para API sem cookie (app nativo / terceiros) — fora do escopo; o Bootgly também tem `Security\JWT` + guard JWT nativos |
| `league/oauth2-server` | Servidor OAuth2 completo | Muito além do necessário para login próprio |
| `delight-im/auth` | Auth completa (cadastro, reset, remember) | Acoplada a PDO e `$_SESSION`/superglobais, que não existem no servidor event-loop do Bootgly |

**Quando reavaliar**: app nativo → JWT nativo do Bootgly; login social → avaliar
`league/oauth2-client`.

## R2. Onde guardar o nome do usuário

**Decision**: a tabela `users` ganha a coluna `name` (default `''`). O Service chama
`Security\Users::enroll(email, senha)` e, em seguida, o Repository grava o nome.

**Rationale**: `enroll()` só conhece e-mail e senha. Gravar o nome logo depois mantém o store do
framework intacto (com seu tratamento de duplicidade) e o Repository como dono dos dados de perfil.

**Alternatives considered**: inserir tudo num INSERT próprio com `Password->hash()` — perderia a
detecção de colisão de chave única já tratada pelo store.

## R3. Proteção contra CSRF numa API com cookie de sessão

**Decision**: middleware `RequireJSON` nas rotas de escrita: só aceita `Content-Type:
application/json`; qualquer outra coisa recebe 415. Cookie com `SameSite=Lax`.

**Rationale**: um formulário HTML de outro site não consegue enviar `application/json` sem
preflight CORS, e a API não libera CORS. Evita o token CSRF por requisição, desnecessário para
uma SPA do mesmo domínio.

**Alternatives considered**: middleware `CSRF` do Bootgly (token por formulário) — próprio para
páginas renderizadas no servidor; adicionaria um passo extra no front sem ganho real aqui.

## R4. Rate limit

**Decision**: `RateLimit` do Bootgly por IP (`$Request->peer`): login 5/60 s, cadastro 5/600 s
(FR-011). Cache padrão (memória do worker), suficiente com 1 worker.

## R5. Formato de erro

**Decision**: `Web\API\Problems` (middleware) + `Web\API\Problem` → `application/problem+json`;
erros de validação levam `errors: {campo: [mensagens]}` (FR-012). O Service lança exceções do
domínio (`Services\Failures\*`) e o Controller as traduz em `Problem`, mantendo o Service livre de
HTTP (princípio II).
