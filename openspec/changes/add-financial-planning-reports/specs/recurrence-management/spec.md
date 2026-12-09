# Spec Delta

## Purpose

Permite controlar modelos recorrentes ao longo do tempo com ativação, edição, previsão e alertas contra possíveis duplicidades.

## ADDED Requirements

### Requirement: Pausar e reativar recorrência
O sistema MUST permitir pausar uma recorrência ativa e reativar uma recorrência pausada sem excluir ocorrências realizadas.

#### Scenario: Recorrência pausada
- **WHEN** o usuário pausa um modelo ativo
- **THEN** o modelo deixa de gerar novas ocorrências e o histórico realizado permanece disponível

#### Scenario: Recorrência reativada
- **WHEN** o usuário reativa um modelo pausado
- **THEN** o modelo volta a gerar ocorrências ausentes dentro do período válido

### Requirement: Editar período e valores do modelo
O sistema MUST permitir editar início, fim, dia e valor de um modelo, preservando ocorrências realizadas e ajustando somente as ocorrências futuras pendentes.

#### Scenario: Fim estendido
- **WHEN** o usuário amplia o mês final de uma recorrência
- **THEN** as ocorrências ausentes do novo período são criadas

#### Scenario: Fim reduzido
- **WHEN** o usuário reduz o mês final
- **THEN** ocorrências pendentes posteriores ao novo fim são removidas das projeções

### Requirement: Visualizar próximas ocorrências
Antes de salvar um modelo, o sistema MUST exibir as próximas seis ocorrências calculadas a partir de início, fim e dia informados.

#### Scenario: Prévia sem gravação
- **WHEN** o usuário informa um modelo recorrente ainda não salvo
- **THEN** a interface mostra as seis próximas datas e valores sem persistir o modelo

#### Scenario: Ajuste para mês curto
- **WHEN** o dia escolhido não existe em um mês da prévia
- **THEN** a prévia mostra o último dia daquele mês

### Requirement: Alertar possível recorrência duplicada
O sistema MUST alertar quando um novo modelo tiver mesma origem, tipo, categoria, dia e valor de outro modelo ativo com períodos sobrepostos.

#### Scenario: Possível duplicidade
- **WHEN** o usuário tenta criar um modelo equivalente a outro ativo no mesmo período
- **THEN** o sistema apresenta um alerta identificando o modelo existente e exige confirmação explícita antes de salvar
