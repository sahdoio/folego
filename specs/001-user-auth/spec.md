# Feature Specification: Autenticação de usuários (cadastro, login e sessão)

**Feature Branch**: `001-user-auth`

**Created**: 2026-12-10

**Status**: Implemented

**Input**: User description: "Começar pela autenticação simples de usuário: tabela de users, cadastro, login e logout, para ver como o framework funciona. Arquitetura em camadas, com os controllers chamando uma camada de Service."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Criar conta (Priority: P1)

Uma pessoa que ainda não usa o app informa nome, e-mail e senha e cria a sua conta. Ao terminar,
ela já fica conectada, sem precisar entrar de novo.

**Why this priority**: sem conta não existe nenhum outro fluxo do produto (personal, aluno, treinos).
É a porta de entrada.

**Independent Test**: cadastrar uma conta nova e confirmar que a resposta traz os dados da conta e
que, na mesma sessão, a consulta "quem sou eu" devolve essa conta.

**Acceptance Scenarios**:

1. **Given** um e-mail ainda não cadastrado, **When** a pessoa envia nome, e-mail e senha válidos,
   **Then** a conta é criada, a pessoa fica conectada e recebe os dados públicos da conta
   (id, nome, e-mail, data de criação), nunca a senha.
2. **Given** um e-mail que já tem conta, **When** alguém tenta se cadastrar com ele,
   **Then** o cadastro é recusado com a mensagem "Este e-mail já está cadastrado." e nada é alterado.
3. **Given** dados inválidos (nome vazio, e-mail mal formado, senha curta ou confirmação diferente),
   **When** a pessoa envia o cadastro, **Then** ele é recusado e cada campo com problema recebe uma
   mensagem própria.

---

### User Story 2 - Entrar e sair (Priority: P1)

Quem já tem conta entra com e-mail e senha e, quando quiser, sai. Sair encerra a sessão naquele
dispositivo.

**Why this priority**: junto com o cadastro, forma o fluxo mínimo de autenticação; sem ele a conta
só funciona no dia em que foi criada.

**Independent Test**: com uma conta existente (cadastrada ou de demonstração), entrar, verificar
"quem sou eu", sair e verificar que "quem sou eu" passa a responder "não autenticado".

**Acceptance Scenarios**:

1. **Given** uma conta existente, **When** a pessoa envia e-mail e senha corretos,
   **Then** ela fica conectada e recebe os dados públicos da conta.
2. **Given** senha errada **ou** e-mail inexistente, **When** a pessoa tenta entrar,
   **Then** recebe sempre a mesma mensagem, "E-mail ou senha inválidos.", sem indicar qual dos dois
   está errado.
3. **Given** uma pessoa conectada, **When** ela sai, **Then** a sessão é encerrada e as próximas
   requisições dela são tratadas como não autenticadas.
4. **Given** muitas tentativas de login seguidas a partir da mesma origem, **When** o limite é
   ultrapassado, **Then** novas tentativas são recusadas temporariamente com aviso para tentar
   mais tarde.

---

### User Story 3 - Saber quem está conectado (Priority: P2)

O app (e futuramente as telas de personal e aluno) precisa perguntar "quem está conectado agora?"
para decidir o que mostrar.

**Why this priority**: é o que as próximas features vão consumir; não entrega valor isolado ao
usuário final, por isso P2.

**Independent Test**: sem sessão, a consulta responde "não autenticado"; depois de entrar, responde
com os dados públicos da conta.

**Acceptance Scenarios**:

1. **Given** uma pessoa conectada, **When** o app consulta a sessão atual, **Then** recebe id, nome,
   e-mail e data de criação da conta.
2. **Given** ninguém conectado, **When** o app consulta a sessão atual, **Then** recebe "não
   autenticado".

---

### Edge Cases

- E-mail com maiúsculas ou espaços nas pontas é tratado como o mesmo e-mail
  (`Ana@Email.com ` = `ana@email.com`), tanto no cadastro quanto no login.
- Duas requisições simultâneas de cadastro com o mesmo e-mail: só uma conta é criada; a outra recebe
  "Este e-mail já está cadastrado.".
- Entrar estando já conectado com outra conta: a sessão anterior é substituída pela nova.
- Sair sem estar conectado: responde com sucesso (operação idempotente), sem erro.
- Requisições de escrita que não sejam JSON são recusadas (proteção contra envio de formulário de
  outro site).
- Conta removida do banco enquanto a sessão ainda existe: a consulta de sessão responde
  "não autenticado".

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema MUST permitir criar uma conta com nome (1 a 120 caracteres), e-mail válido e
  senha.
- **FR-002**: O sistema MUST exigir senha com no mínimo 8 caracteres e confirmação idêntica.
- **FR-003**: O sistema MUST normalizar o e-mail (remover espaços das pontas e converter para
  minúsculas) antes de salvar ou comparar.
- **FR-004**: O sistema MUST impedir duas contas com o mesmo e-mail, inclusive sob requisições
  simultâneas.
- **FR-005**: O sistema MUST guardar a senha apenas como hash forte e nunca devolvê-la nem registrá-la
  em logs.
- **FR-006**: O sistema MUST conectar a pessoa automaticamente após o cadastro.
- **FR-007**: O sistema MUST permitir entrar com e-mail e senha e responder com mensagem única para
  qualquer falha de credencial, com tempo de resposta equivalente para e-mail existente ou não.
- **FR-008**: O sistema MUST gerar um novo identificador de sessão ao entrar e ao sair.
- **FR-009**: O sistema MUST permitir sair, encerrando a sessão do dispositivo.
- **FR-010**: O sistema MUST informar a conta conectada (id, nome, e-mail, data de criação) ou
  "não autenticado".
- **FR-011**: O sistema MUST limitar tentativas de login a 5 por minuto e de cadastro a 5 a cada
  10 minutos, por origem.
- **FR-012**: As respostas de erro MUST seguir um formato único e estruturado, com mensagens em
  português e, quando for erro de validação, a lista de erros por campo.
- **FR-013**: A sessão MUST durar até 30 dias sem nova autenticação.

### Key Entities

- **Usuário (User)**: pessoa com conta no app. Atributos: identificador, nome, e-mail (único,
  normalizado), senha (somente hash), data de verificação de e-mail (vazia nesta feature), data de
  criação. Papéis (personal/aluno) ficam para uma próxima spec.
- **Sessão**: vínculo entre um dispositivo e um usuário conectado; criada no cadastro/login,
  destruída no logout ou ao expirar.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Uma pessoa cria a conta e fica conectada em uma única etapa, em menos de 1 minuto.
- **SC-002**: 100% das tentativas com credenciais erradas recebem a mesma mensagem, sem diferença
  perceptível de tempo entre e-mail existente e inexistente.
- **SC-003**: Nenhuma senha em texto aparece no banco, em respostas ou em logs (verificável por
  inspeção).
- **SC-004**: Cadastro, login, logout e consulta da sessão respondem em menos de 1 segundo cada,
  em ambiente local.
- **SC-005**: Todos os cenários de aceitação acima passam no roteiro de verificação da feature.

## Assumptions

- Esta feature entrega apenas a API; as telas virão em uma spec seguinte.
- Sem verificação de e-mail, "lembrar de mim", recuperação de senha, troca de senha ou login social
  nesta etapa (próximas specs).
- Sem papéis (personal/aluno) nesta etapa; toda conta é apenas "usuário".
- O app web é servido pelo mesmo domínio da API, então a sessão por cookie atende; apps de terceiros
  ou nativos (token) ficam fora do escopo.
- Uma conta de demonstração é criada automaticamente no ambiente de desenvolvimento para facilitar
  testes.
