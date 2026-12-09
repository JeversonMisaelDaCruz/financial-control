# Spec Delta

## Purpose

Transforma o histórico financeiro em relatórios mensais comparáveis, com despesas relevantes, categorias dominantes e visão CPF × CNPJ.

## ADDED Requirements

### Requirement: Apresentar evolução mensal
O sistema MUST apresentar receitas realizadas, despesas realizadas e saldo mensal em uma série de até doze meses terminada no mês selecionado, respeitando a origem escolhida.

#### Scenario: Evolução de seis meses
- **WHEN** o usuário seleciona um mês com histórico anterior
- **THEN** o relatório mostra a evolução mês a mês com receitas, despesas e saldo

### Requirement: Apresentar maiores despesas
O sistema MUST listar as despesas realizadas do mês em ordem decrescente de valor, incluindo descrição, categoria, origem, data e valor.

#### Scenario: Ranking por valor
- **WHEN** existem várias despesas realizadas no mês
- **THEN** as maiores aparecem primeiro

### Requirement: Apresentar categorias dominantes
O sistema MUST agregar despesas realizadas por categoria, ordenar pelo maior total e mostrar percentual de cada categoria sobre o total de despesas do período.

#### Scenario: Participação por categoria
- **WHEN** duas categorias concentram as despesas do mês
- **THEN** cada categoria exibe seu total e percentual do total geral

### Requirement: Comparar CPF e CNPJ
O sistema MUST apresentar lado a lado receitas, despesas, saldo realizado e saldo projetado de CPF e CNPJ para o mês selecionado.

#### Scenario: Comparação mensal
- **WHEN** o usuário abre o relatório comparativo
- **THEN** CPF e CNPJ aparecem com os mesmos indicadores lado a lado

### Requirement: Exportar relatório em CSV
O sistema MUST exportar um relatório CSV com seções de evolução mensal, maiores despesas, categorias dominantes e comparação de origens, respeitando o mês e a origem selecionados.

#### Scenario: Exportação do período
- **WHEN** o usuário exporta um relatório filtrado
- **THEN** o arquivo contém os mesmos valores exibidos nas seções do relatório
