# Spec Delta

## Purpose

Permite planejar limites de gastos e metas de economia por mês, categoria e origem, acompanhando o progresso com valores realizados.

## ADDED Requirements

### Requirement: Gerenciar orçamento mensal por categoria
O sistema MUST permitir criar e alterar um orçamento com mês, categoria, origem CPF/CNPJ ou consolidada e limite positivo, com no máximo um orçamento por combinação.

#### Scenario: Orçamento criado
- **WHEN** o usuário informa mês, categoria, origem e limite válido
- **THEN** o orçamento passa a acompanhar as despesas realizadas daquela combinação

#### Scenario: Orçamento duplicado
- **WHEN** já existe orçamento para a mesma combinação de mês, categoria e origem
- **THEN** o sistema impede a duplicidade e orienta a editar o existente

### Requirement: Calcular consumo do orçamento
O sistema MUST calcular o valor consumido por despesas realizadas do mês, categoria e origem, além do saldo restante e percentual de consumo.

#### Scenario: Consumo parcial
- **WHEN** o limite é 1.000 e as despesas realizadas somam 400
- **THEN** o sistema mostra 400 consumidos, 600 restantes e 40% consumidos

#### Scenario: Orçamento excedido
- **WHEN** as despesas realizadas superam o limite
- **THEN** o sistema mostra percentual acima de 100% e saldo restante negativo

### Requirement: Sinalizar estado do orçamento
O sistema MUST classificar o orçamento como dentro do limite, em atenção a partir de 80% ou excedido acima de 100%.

#### Scenario: Atenção ao limite
- **WHEN** o consumo atinge 80% do limite
- **THEN** a interface apresenta o estado em atenção

#### Scenario: Limite excedido
- **WHEN** o consumo ultrapassa 100% do limite
- **THEN** a interface apresenta o estado excedido

### Requirement: Gerenciar meta mensal de economia
O sistema MUST permitir definir e alterar uma meta positiva por mês e origem CPF/CNPJ ou consolidada.

#### Scenario: Meta definida
- **WHEN** o usuário define uma meta de economia para o mês
- **THEN** a meta passa a ser acompanhada no painel de planejamento

### Requirement: Calcular progresso da meta
O sistema MUST calcular o progresso usando receitas realizadas menos despesas realizadas do mês e origem, indicando valor restante ou conclusão.

#### Scenario: Meta parcialmente atingida
- **WHEN** a meta é 500 e o saldo realizado do mês é 200
- **THEN** o sistema mostra 200 de progresso e 300 restantes

#### Scenario: Meta atingida
- **WHEN** o saldo realizado é igual ou superior à meta
- **THEN** a interface identifica a meta como atingida
