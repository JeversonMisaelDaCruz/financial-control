# Spec Delta

## Purpose

Apresenta a saúde financeira do mês selecionado por meio de totais realizados, projeções, saldos acumulados, filtros e exportação dos lançamentos.

## ADDED Requirements

### Requirement: Exibir resumo mensal realizado
O sistema MUST mostrar, para o mês selecionado, o total de receitas realizadas, o total de despesas realizadas e o saldo realizado no período.

#### Scenario: Resumo do mês
- **WHEN** o usuário seleciona um mês com receitas e despesas realizadas
- **THEN** o painel exibe totais de receita, despesa e saldo realizado daquele mês

#### Scenario: Mês sem movimentação realizada
- **WHEN** o usuário seleciona um mês sem receitas ou despesas realizadas
- **THEN** o painel exibe os três totais realizados como zero

### Requirement: Filtrar por origem financeira
O sistema MUST permitir visualizar o painel consolidado com CPF e CNPJ ou filtrado somente por CPF ou somente por CNPJ.

#### Scenario: Visão consolidada
- **WHEN** o usuário seleciona a visão consolidada
- **THEN** os totais incluem lançamentos das origens CPF e CNPJ

#### Scenario: Visão filtrada
- **WHEN** o usuário seleciona somente CNPJ
- **THEN** os totais excluem lançamentos vinculados à origem CPF

### Requirement: Calcular projeção mensal
O sistema MUST apresentar a projeção do mês somando os valores realizados aos lançamentos previstos que ainda não foram confirmados.

#### Scenario: Projeção com receita pendente
- **WHEN** o mês contém uma receita realizada de 1.000, uma despesa realizada de 400 e uma receita prevista de 300
- **THEN** a projeção mostra saldo realizado de 600 e saldo projetado de 900

#### Scenario: Lançamento confirmado não é somado duas vezes
- **WHEN** uma receita prevista de 300 é confirmada
- **THEN** ela passa a compor o saldo realizado e deixa de compor o valor previsto pendente

### Requirement: Calcular saldo acumulado
O sistema MUST calcular o saldo acumulado até o mês selecionado somando saldo inicial e receitas realizadas e subtraindo despesas realizadas, com visão consolidada e por origem.

#### Scenario: Saldo acumulado com saldo inicial
- **WHEN** a origem CPF tem saldo inicial de 500, receitas realizadas de 2.000 e despesas realizadas de 1.200 até o mês selecionado
- **THEN** o saldo acumulado da origem CPF é 1.300

#### Scenario: Visão consolidada do saldo
- **WHEN** o usuário visualiza o saldo acumulado consolidado
- **THEN** o total é a soma dos saldos acumulados de CPF e CNPJ

### Requirement: Definir saldo inicial por origem
O sistema MUST permitir definir e alterar um saldo inicial para CPF e CNPJ. O saldo inicial MUST ser usado no cálculo do acumulado sem gerar um lançamento financeiro.

#### Scenario: Saldo inicial definido
- **WHEN** o usuário define saldo inicial de 500 para CPF
- **THEN** o saldo acumulado da origem CPF passa a considerar esse valor

#### Scenario: Saldo inicial padrão
- **WHEN** nenhum saldo inicial foi definido para uma origem
- **THEN** o sistema usa saldo inicial zero nos cálculos

### Requirement: Filtrar lançamentos
O sistema MUST permitir filtrar a tabela de lançamentos por mês, origem, tipo, classe, categoria e situação.

#### Scenario: Filtro combinado
- **WHEN** o usuário filtra por origem CPF, despesas e situação realizada
- **THEN** a tabela lista somente despesas realizadas da origem CPF no mês selecionado

### Requirement: Exibir gráfico simples
O sistema MUST apresentar um gráfico simples comparando receitas e despesas realizadas dos últimos meses disponíveis, respeitando o filtro de origem.

#### Scenario: Evolução mensal
- **WHEN** existem receitas e despesas realizadas em meses anteriores
- **THEN** o gráfico mostra uma comparação visual mês a mês

### Requirement: Exportar lançamentos filtrados
O sistema MUST exportar para CSV os mesmos lançamentos exibidos na tabela, respeitando os filtros ativos no momento da exportação.

#### Scenario: Exportação com filtro
- **WHEN** o usuário aplica o filtro de despesas variáveis realizadas e exporta o CSV
- **THEN** o arquivo contém somente lançamentos que satisfazem esse filtro

### Requirement: Apresentar interface localizada e responsiva
A interface MUST usar português brasileiro, formatar moedas em reais e adaptar o layout a telas de diferentes tamanhos.

#### Scenario: Formatação em reais
- **WHEN** o usuário visualiza um lançamento de valor 1234.56
- **THEN** a interface apresenta o valor no formato brasileiro de reais

#### Scenario: Layout em tela pequena
- **WHEN** o usuário abre a interface em uma tela estreita
- **THEN** resumo, gráfico e tabela permanecem utilizáveis sem rolagem horizontal obrigatória
