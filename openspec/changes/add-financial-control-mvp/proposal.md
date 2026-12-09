# Proposal

## Why

O usuário precisa acompanhar receitas e despesas de CPF e CNPJ em um único sistema local, sem depender de nuvem, importação bancária ou uma solução contábil. Um MVP leve e simples permite entender quanto entrou, quanto saiu, quanto restou e o que está previsto para os próximos meses.

## What Changes

- Cria uma aplicação local para um único usuário, acessível somente por `http://localhost`.
- Adiciona backend em Go com Gin e persistência em arquivo SQLite.
- Adiciona frontend Next.js com TypeScript, compilado como site estático e servido pelo próprio executável Go.
- Introduz origens financeiras `CPF` e `CNPJ`, com visão consolidada e filtrada, sem armazenar os números dos documentos.
- Adiciona lançamentos individuais de receita e despesa variável com situação `previsto` ou `realizado`, categoria, data e valor.
- Permite confirmar lançamentos previstos com valor e data efetivos ajustados.
- Adiciona modelos de recorrência mensal para receitas e despesas fixas; lançamentos fixos só são criados como modelos recorrentes.
- Calcula resumo mensal realizado, projeção mensal e saldo acumulado consolidado ou por origem, usando saldo inicial opcional.
- Exibe tela responsiva em português com valores em reais, filtros, gráfico simples e tabela de lançamentos.
- Exporta para CSV os lançamentos visíveis com os filtros aplicados.
- Mantém fora do escopo login, sincronização, importação bancária, cálculo fiscal e funções contábeis.

## Capabilities

### New Capabilities

- `financial-transactions`: gerenciamento de categorias, lançamentos previstos e realizados, confirmação e recorrências mensais.
- `financial-dashboard`: resumo mensal, projeções, saldos acumulados, filtros, gráfico simples e exportação CSV.
- `local-runtime`: inicialização como aplicativo local em um único executável, servindo API e interface com banco SQLite.

### Modified Capabilities

Nenhuma capacidade existente será modificada.

## Impact

- Cria uma estrutura nova de aplicação no repositório, atualmente vazio de código.
- Introduz Go, Gin, SQLite e Next.js como dependências principais.
- Adiciona um banco de dados local em arquivo e um executável autocontido.
- Não altera serviços externos, APIs públicas, autenticação ou infraestrutura remota.
