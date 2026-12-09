# Design

## Context

O sistema já possui lançamentos, recorrências, painel e exportação em Go/Gin/SQLite e Next.js estático. A mudança adiciona planejamento e relatórios sobre esse modelo, sem alterar o comportamento financeiro existente.

## Goals / Non-Goals

**Goals:**

- Gerenciar modelos recorrentes sem depender da edição de ocorrências individuais.
- Calcular orçamentos e metas a partir de valores realizados.
- Produzir relatórios agregados e exportáveis com consultas SQL.
- Manter dados locais, resposta rápida e interface consistente.

**Non-Goals:**

- Contabilidade de partidas dobradas ou regras fiscais.
- Integrações externas, notificações remotas ou sincronização.
- Biblioteca visual nova ou servidor frontend adicional.

## Decisions

### 1. Extensões de recorrência

Novos endpoints:

```text
POST  /api/recurrences/preview
POST  /api/recurrences/check-duplicate
PATCH /api/recurrences/:id/status
PUT   /api/recurrences/:id
```

- `preview` calcula seis ocorrências sem escrever no banco, reutilizando o ajuste para meses curtos.
- `check-duplicate` compara origem, tipo, categoria, dia e valor e verifica sobreposição de períodos. Retorna os modelos encontrados; a interface exige confirmação explícita para continuar.
- `status` altera `active` sem apagar histórico. Na reativação, a rotina de geração complementa meses ausentes.
- `PUT` edita o modelo completo, atualiza ocorrências futuras pendentes, preserva realizadas e aplica o novo período.

O endpoint atual com `scope` e `from_transaction_id` permanece para operações iniciadas em uma ocorrência.

### 2. Modelo de planejamento

```text
budgets
- id INTEGER PRIMARY KEY
- month TEXT NOT NULL
- category_id INTEGER NOT NULL REFERENCES categories(id)
- origin_code TEXT NOT NULL ('all', 'cpf' ou 'cnpj')
- limit_cents INTEGER NOT NULL CHECK > 0
- created_at, updated_at
- UNIQUE (month, category_id, origin_code)

savings_goals
- id INTEGER PRIMARY KEY
- month TEXT NOT NULL
- origin_code TEXT NOT NULL ('all', 'cpf' ou 'cnpj')
- target_cents INTEGER NOT NULL CHECK > 0
- created_at, updated_at
- UNIQUE (month, origin_code)
```

Consultas usam `realized_date` e `realized_amount_cents`. O consumo é calculado no momento da leitura, evitando totais desatualizados.

### 3. API de planejamento

```text
GET    /api/planning?month=YYYY-MM&origin=all|cpf|cnpj
POST   /api/budgets
PUT    /api/budgets/:id
DELETE /api/budgets/:id
PUT    /api/savings-goals
```

`planning` retorna orçamentos com limite, consumido, restante, percentual e estado, além da meta com progresso e valor restante. A visão `all` combina CPF e CNPJ.

### 4. Relatórios em uma consulta agregada

```text
GET /api/reports?month=YYYY-MM&origin=all|cpf|cnpj
GET /api/reports.csv?month=YYYY-MM&origin=all|cpf|cnpj
```

O relatório contém:

- Série mensal de até doze meses.
- Despesas ordenadas por valor, limitadas às dez maiores.
- Totais e percentuais por categoria.
- Comparação CPF × CNPJ independente do filtro principal.

O CSV reutiliza as mesmas consultas e a proteção contra fórmulas já aplicada ao CSV de lançamentos.

### 5. Interface

- Adicionar navegação `Planejamento` e `Relatórios`.
- Recorrências: edição completa, pausar/reativar, prévia e modal de duplicidade.
- Planejamento: cartões de orçamento com barras de consumo e formulário de meta.
- Relatórios: gráfico mensal, ranking de despesas, categorias e comparação de origens.
- Manter componentes existentes, valores em centavos e formatação brasileira.

## Risks / Trade-offs

- **Alerta de duplicidade pode gerar falso positivo** → é um alerta confirmável, não um bloqueio automático.
- **Alterar períodos modifica projeções futuras** → somente ocorrências pendentes são alteradas; histórico realizado permanece.
- **Relatórios crescem com o volume** → consultas agregadas no SQLite, dez maiores despesas e série limitada a doze meses.
- **Migração em banco existente** → apenas tabelas e índices aditivos, sem reescrita dos lançamentos.

## Migration Plan

Uma migração adicional cria `budgets`, `savings_goals` e índices. A operação é idempotente e compatível com bancos existentes. Em rollback da aplicação, as tabelas podem permanecer sem afetar o MVP anterior.

## Open Questions

Nenhuma decisão bloqueante resta.
