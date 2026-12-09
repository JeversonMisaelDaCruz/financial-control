# Proposal

## Why

O MVP controla lançamentos, mas ainda falta gerenciar recorrências sem editar ocorrências individuais, planejar limites de gastos e transformar o histórico em decisões. O objetivo é tornar o sistema útil para prevenir problemas financeiros, não apenas registrar o passado.

## What Changes

- Permite pausar e reativar modelos recorrentes sem perder o histórico.
- Expõe edição de início, fim, dia e valor do modelo pela interface.
- Mostra as próximas ocorrências antes de salvar um modelo recorrente.
- Alerta possíveis duplicidades antes de confirmar uma recorrência nova.
- Adiciona orçamentos mensais por categoria e origem CPF/CNPJ ou consolidada.
- Adiciona metas de economia mensal por origem e acompanha progresso.
- Adiciona relatórios de evolução mensal, maiores despesas, categorias dominantes e comparação CPF × CNPJ.
- Permite exportar os relatórios em CSV.
- Mantém a operação local, sem login, nuvem ou serviços externos.

## Capabilities

### New Capabilities

- `recurrence-management`: gestão dos modelos recorrentes, sua ativação, edição, previsão e prevenção de duplicidades.
- `budgets-goals`: orçamentos por categoria e metas de economia, com consumo e progresso mensal.
- `financial-reports`: consolidação de relatórios financeiros, comparativos e exportação.

### Modified Capabilities

Nenhuma capacidade arquivada existente será modificada.

## Impact

- Adiciona tabelas, consultas e endpoints para orçamentos, metas e relatórios.
- Amplia a área de recorrências e adiciona novas telas de planejamento e relatórios no Next.js.
- Introduz migrações SQLite compatíveis com bancos existentes.
- Mantém o binário único Go e o frontend estático embutido.
