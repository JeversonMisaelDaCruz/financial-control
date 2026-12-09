# Design

## Context

O repositório é um projeto novo sem código de aplicação. Go 1.26.2, Node.js 26.14.0 e npm 11.21.3 já estão disponíveis na máquina de desenvolvimento. A motivação e o escopo estão em `proposal.md`; este documento define a abordagem técnica.

## Goals / Non-Goals

**Goals:**

- Executar interface e API em um único processo local.
- Manter os dados disponíveis offline em um arquivo SQLite explícito.
- Representar dinheiro sem arredondamento e datas sem deslocamento de fuso.
- Materializar ocorrências mensais de forma previsível e prevenir duplicidade.
- Manter o frontend simples, responsivo e sem dependências visuais pesadas.

**Non-Goals:**

- Autenticação, múltiplos usuários, sincronização ou acesso remoto.
- Contabilidade, cálculo fiscal, conciliação bancária ou importação de extratos.
- Migração de dados de outro sistema.
- Implantação em servidor ou orquestração com Docker.

## Decisions

### 1. Estrutura em monorepo Go com frontend Next

A aplicação será organizada como um módulo Go com o frontend em `web/`:

```text
cmd/financial-control/       ponto de entrada e configuração
internal/config/             endereço e caminho do banco
internal/database/           conexão, migrações e transações
internal/transactions/       lançamentos, categorias e recorrências
internal/dashboard/          consultas de resumo e exportação
internal/httpapi/            handlers Gin e serialização
web/                         Next.js com TypeScript
```

**Rationale:** separa regras financeiras de transporte e persistência sem criar serviços distribuídos. A alternativa de repositórios ou processos separados aumentaria a operação sem benefício para um MVP local.

### 2. Um processo Go serve API e frontend estático

O Next.js será configurado com exportação estática para `web/out`. O Go usará `embed.FS` para incluir esses arquivos no binário. Rotas `/api/*` serão registradas antes das rotas estáticas, e uma rota de fallback servirá a interface.

Em desenvolvimento, o servidor do Next pode atuar como proxy de `/api` para o backend local, mantendo a interface e a API no mesmo host sem CORS.

**Alternativa considerada:** executar Next e Go como dois processos também em produção. Foi rejeitada porque exigiria gerenciar dois serviços e o Node em tempo de execução, enfraquecendo o objetivo de um único executável.

### 3. SQLite com driver em Go puro

O backend usará `database/sql` com o driver `modernc.org/sqlite`. As migrações serão arquivos SQL versionados embutidos no binário e aplicados em transação durante a inicialização.

**Alternativas consideradas:**

- `mattn/go-sqlite3`: maduro, mas depende de CGO e complica a construção de um binário autocontido.
- Banco embutido não relacional: reduziria a conveniência de filtros, agregações e exportação exigidas pelo painel.
- Postgres ou outro serviço: adicionaria operação externa sem necessidade para um usuário local.

### 4. Dinheiro em centavos e datas em formato local sem fuso

Valores serão persistidos e transmitidos como inteiros em centavos (`amount_cents`). O frontend converterá a entrada decimal brasileira para centeiros antes de enviar e formatará reais apenas para exibição.

Datas de competência serão strings `YYYY-MM-DD`, e o período mensal será `YYYY-MM`. O sistema não converterá datas para UTC nem para `time.Time` com fuso ao calcular um mês.

**Alternativas consideradas:**

- `float64`: pode gerar arredondamento em somas financeiras.
- Timestamp UTC: um fuso implícito pode mudar o mês de um lançamento local.

### 5. Modelo de dados

```text
origins
- code TEXT PRIMARY KEY             ('cpf' ou 'cnpj')
- name TEXT NOT NULL
- initial_balance_cents INTEGER NOT NULL DEFAULT 0

categories
- id INTEGER PRIMARY KEY
- name TEXT NOT NULL UNIQUE
- created_at TEXT NOT NULL
- updated_at TEXT NOT NULL

recurrence_templates
- id TEXT PRIMARY KEY
- origin_code TEXT NOT NULL REFERENCES origins(code)
- type TEXT NOT NULL                 ('income' ou 'expense')
- description TEXT NOT NULL
- category_id INTEGER NOT NULL REFERENCES categories(id)
- expected_amount_cents INTEGER NOT NULL
- day_of_month INTEGER NOT NULL
- start_month TEXT NOT NULL          ('YYYY-MM')
- end_month TEXT                     ('YYYY-MM', nullable)
- active INTEGER NOT NULL
- created_at TEXT NOT NULL
- updated_at TEXT NOT NULL

transactions
- id TEXT PRIMARY KEY
- origin_code TEXT NOT NULL REFERENCES origins(code)
- type TEXT NOT NULL                 ('income' ou 'expense')
- class TEXT NOT NULL                ('fixed' em ocorrências recorrentes ou 'variable')
- category_id INTEGER NOT NULL REFERENCES categories(id)
- description TEXT NOT NULL
- expected_amount_cents INTEGER NOT NULL
- expected_date TEXT NOT NULL        ('YYYY-MM-DD')
- realized_amount_cents INTEGER
- realized_date TEXT                 ('YYYY-MM-DD', nullable)
- status TEXT NOT NULL               ('pending' ou 'realized')
- recurrence_id TEXT REFERENCES recurrence_templates(id)
- recurrence_month TEXT              ('YYYY-MM', nullable)
- deleted_at TEXT
- created_at TEXT NOT NULL
- updated_at TEXT NOT NULL
- UNIQUE (recurrence_id, recurrence_month)
```

Restrições adicionais:

- Valores devem ser positivos.
- `realized_amount_cents` e `realized_date` são obrigatórios quando `status = realized`.
- `realized_date` determina o mês dos cálculos realizados.
- `expected_date` determina o mês das projeções pendentes.
- Exclusões são lógicas por `deleted_at`, preservando o vínculo de recorrência e evitando que a mesma ocorrência seja gerada novamente.

### 6. Recorrência materializada com horizonte e proteção contra duplicidade

Cada modelo recorrente gera uma transação por mês de referência. A chave única `(recurrence_id, recurrence_month)` impede mais de uma ocorrência do mesmo modelo no mesmo mês.

Na criação de um modelo serão geradas ocorrências pendentes para o mês atual e os próximos 11 meses, limitadas por `start_month` e `end_month`. Na inicialização, o sistema complementará ocorrências ausentes de meses anteriores e do mês atual, mas não recriará ocorrências logicamente excluídas.

O dia do mês será ajustado para o último dia em meses mais curtos.

### 7. Semântica de escopo para alterar ou excluir recorrências

Uma operação recorrente exigirá explicitamente `current` ou `current_and_future`:

- `current` altera ou exclui somente a transação selecionada.
- `current_and_future` atualiza o modelo, a ocorrência selecionada quando ainda está pendente e as ocorrências futuras pendentes, sem reescrever ocorrências já realizadas.
- A exclusão `current_and_future` desativa o modelo e marca como excluídas suas ocorrências pendentes selecionadas e futuras.
- Editar somente o valor ou a data da ocorrência atual não altera o modelo.

Essa regra evita que uma alteração pontual mude o passado ou o futuro sem intenção do usuário.

### 8. API REST e invariantes no domínio

Endpoints previstos:

```text
GET    /api/origins
PUT    /api/origins/:code
GET    /api/categories
POST   /api/categories
PATCH  /api/categories/:id
GET    /api/transactions
POST   /api/transactions
GET    /api/transactions/:id
PATCH  /api/transactions/:id
DELETE /api/transactions/:id
POST   /api/transactions/:id/confirm
GET    /api/recurrences
POST   /api/recurrences
PATCH  /api/recurrences/:id         corpo com scope e from_transaction_id
DELETE /api/recurrences/:id         corpo com scope e from_transaction_id
GET    /api/dashboard?month=YYYY-MM&origin=cpf|cnpj|all
GET    /api/transactions.csv?month=&origin=&type=&class=&category_id=&status=
```

Regras financeiras ficam na camada de domínio, não nos handlers. `POST /api/transactions` cria somente lançamentos variáveis individuais; lançamentos fixos são criados por `POST /api/recurrences` e suas ocorrências geradas são classificadas como fixas. Operações recorrentes recebem `scope` e `from_transaction_id`, permitindo identificar a ocorrência inicial do escopo. Erros de validação retornam campo a campo com HTTP 400; recursos ausentes retornam HTTP 404. A confirmação de um lançamento pendente é uma transação de banco que atualiza valor realizado, data efetiva e situação.

### 9. Cálculos do painel

Para o mês selecionado:

- `realized_income`: soma de receitas realizadas cujo `realized_date` pertence ao mês.
- `realized_expense`: soma de despesas realizadas cujo `realized_date` pertence ao mês.
- `realized_balance`: receita realizada menos despesa realizada.
- `pending_income`: soma de receitas pendentes cujo `expected_date` pertence ao mês.
- `pending_expense`: soma de despesas pendentes cujo `expected_date` pertence ao mês.
- `projected_balance`: saldo realizado mais receitas pendentes menos despesas pendentes.
- `accumulated_balance`: saldo inicial mais receitas realizadas até o fim do mês menos despesas realizadas até o fim do mês.

O filtro de origem será aplicado antes das agregações. `all` calcula CPF e CNPJ juntos.

### 10. Frontend simples com gráfico em SVG

A interface terá uma rota principal com:

- Seletor de mês e origem.
- Cartões de resumo realizado e projetado.
- Gráfico SVG de barras com os últimos seis meses disponíveis.
- Tabela filtrável de lançamentos.
- Formulários de criação, confirmação, edição e exclusão.
- Modal de escopo para operações recorrentes.
- Link de exportação CSV que replica os filtros ativos.

A formatação usará `Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })`. O layout usará CSS Grid/Flex sem framework visual.

### 11. Configuração e execução

O binário aceitará:

```text
-addr 127.0.0.1:8080
-db    caminho do arquivo SQLite
```

O padrão do banco será `financial-control.db` ao lado do executável. O sistema imprimirá o endereço local ao iniciar e criará o banco caso ele não exista. O endereço padrão permanecerá em interface de loopback.

O build de produção produzirá `bin/financial-control`, contendo frontend e backend. O CSV será gerado com delimitador `;`, codificação UTF-8 e cabeçalhos em português para abrir corretamente em planilhas brasileiras.

## Risks / Trade-offs

- **Exportação estática do Next elimina SSR e algumas otimizações próprias de servidor** → os dados vêm da API Go e a aplicação é local, portanto a perda não afeta o MVP.
- **Materializar 12 meses de recorrências pode criar registros antes do necessário** → o volume é pequeno e a chave única mantém a operação idempotente.
- **O sistema local não possui backup automático** → o arquivo SQLite fica visível ao lado do binário e o CSV permite retirada dos dados; backup e restauração podem entrar em uma versão posterior.
- **Sem autenticação** → a configuração padrão escuta apenas em loopback; expor o endereço manualmente deve continuar fora do fluxo recomendado.
- **Exclusão lógica preserva histórico interno** → o crescimento é irrelevante para o volume esperado e evita efeitos indesejados em recorrências.

## Migration Plan

Como o repositório não contém aplicação nem dados existentes, não há migração de dados. A primeira execução criará e versionará o schema localmente. O rollback do MVP consiste em encerrar o processo e remover o binário e o arquivo SQLite criados.

## Open Questions

Nenhuma decisão bloqueante resta. As versões exatas das dependências serão fixadas na criação dos manifestos, usando as versões estáveis disponíveis no momento.
