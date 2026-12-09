# Spec Delta

## Purpose

Organiza receitas e despesas com previsões, realizações e recorrências mensais, mantendo as origens pessoal e empresarial separadas em cada lançamento.

## ADDED Requirements

### Requirement: Criar categoria financeira
O sistema MUST permitir criar uma categoria com nome informado pelo usuário e disponibilizá-la para classificar receitas e despesas.

#### Scenario: Categoria criada
- **WHEN** o usuário informa um nome de categoria válido
- **THEN** a categoria passa a aparecer nas opções de classificação de lançamentos

### Requirement: Editar categoria financeira
O sistema MUST permitir renomear uma categoria existente sem perder sua associação com lançamentos já registrados.

#### Scenario: Categoria renomeada
- **WHEN** o usuário renomeia uma categoria usada em um lançamento existente
- **THEN** o lançamento continua associado à mesma categoria sob o novo nome

### Requirement: Registrar lançamento variável individual
O sistema MUST registrar receita ou despesa variável individual com descrição, valor positivo, origem CPF ou CNPJ, categoria, data e situação prevista ou realizada.

#### Scenario: Receita variável prevista registrada
- **WHEN** o usuário cria uma receita variável prevista vinculada à origem CPF
- **THEN** o sistema armazena a receita com a data esperada e a situação prevista

#### Scenario: Despesa variável realizada registrada
- **WHEN** o usuário cria uma despesa variável realizada vinculada à origem CNPJ
- **THEN** o sistema armazena a despesa com a data efetiva e a situação realizada

### Requirement: Validar dados obrigatórios do lançamento
O sistema MUST rejeitar um lançamento sem descrição, sem categoria, com valor não positivo, com data inválida ou com enumeração fora das opções permitidas.

#### Scenario: Valor inválido
- **WHEN** o usuário tenta registrar um lançamento com valor zero ou negativo
- **THEN** o sistema apresenta um erro de validação e não cria o lançamento

#### Scenario: Campo obrigatório ausente
- **WHEN** o usuário tenta registrar um lançamento sem categoria
- **THEN** o sistema apresenta um erro de validação e não cria o lançamento

### Requirement: Confirmar lançamento previsto
O sistema MUST permitir confirmar um lançamento previsto informando o valor e a data efetivos, que podem ser diferentes dos valores previstos.

#### Scenario: Confirmação com ajustes
- **WHEN** o usuário confirma uma receita prevista alterando valor e data efetiva
- **THEN** o lançamento fica realizado com os novos valor e data informados

### Requirement: Editar lançamento variável
O sistema MUST permitir alterar os dados de um lançamento variável existente, preservando sua situação financeira.

#### Scenario: Lançamento variável atualizado
- **WHEN** o usuário altera a descrição, categoria, valor ou data de uma despesa variável
- **THEN** o lançamento exibe os novos dados em listas e cálculos subsequentes

### Requirement: Excluir lançamento individual
O sistema MUST permitir excluir um lançamento individual e removê-lo de listagens, filtros e cálculos financeiros.

#### Scenario: Lançamento excluído
- **WHEN** o usuário confirma a exclusão de uma despesa variável
- **THEN** a despesa não aparece mais nas listagens nem entra nos cálculos do período

### Requirement: Criar recorrência mensal fixa
O sistema MUST permitir que receita ou despesa fixa seja criada somente como modelo mensal. Cada modelo MUST gerar no máximo uma ocorrência prevista e classificada como fixa por mês.

#### Scenario: Ocorrência mensal gerada
- **WHEN** o usuário cria uma receita fixa mensal na origem CPF
- **THEN** o sistema disponibiliza uma ocorrência prevista e fixa no mês corrente e nas ocorrências futuras do modelo

#### Scenario: Ocorrência mensal não duplicada
- **WHEN** o sistema verifica novamente um mês que já contém uma ocorrência de um modelo
- **THEN** uma nova ocorrência do mesmo modelo não é criada

#### Scenario: Lançamento fixo sem modelo rejeitado
- **WHEN** o usuário tenta criar um lançamento fixo individual sem recorrência
- **THEN** o sistema exige a criação de um modelo mensal e não cria o lançamento individual

### Requirement: Recompletar ocorrências recorrentes ausentes
Na inicialização, o sistema MUST gerar ocorrências pendentes ausentes do mês corrente e de meses anteriores cobertos pelo modelo, sem recriar ocorrências logicamente excluídas.

#### Scenario: Meses sem inicialização compensados
- **WHEN** o aplicativo é iniciado após meses sem execução
- **THEN** o sistema cria uma ocorrência pendente para cada mês coberto ausente

#### Scenario: Exclusão lógica preservada
- **WHEN** um mês possui uma ocorrência logicamente excluída
- **THEN** a inicialização não cria outra ocorrência para o mesmo modelo e mês

### Requirement: Editar recorrência com escopo
O sistema MUST perguntar se uma alteração em uma ocorrência recorrente se aplica somente àquela ocorrência ou àquela e às ocorrências futuras do modelo.

#### Scenario: Somente a ocorrência atual
- **WHEN** o usuário altera somente a ocorrência atual de uma despesa fixa
- **THEN** o modelo e as ocorrências futuras permanecem inalterados

#### Scenario: Ocorrência atual e futuras
- **WHEN** o usuário altera a ocorrência atual e as futuras de uma receita fixa
- **THEN** as ocorrências futuras passam a usar os novos dados do modelo

### Requirement: Excluir recorrência com escopo
O sistema MUST perguntar se a exclusão de uma ocorrência recorrente se aplica somente àquela ocorrência ou àquela e às ocorrências futuras do modelo.

#### Scenario: Somente a ocorrência atual excluída
- **WHEN** o usuário exclui somente a ocorrência atual de um modelo recorrente
- **THEN** essa ocorrência desaparece, mas as futuras continuam previstas

#### Scenario: Ocorrência atual e futuras excluídas
- **WHEN** o usuário exclui a ocorrência atual e as futuras de um modelo
- **THEN** esse modelo deixa de gerar novas ocorrências

### Requirement: Identificar origem sem expor documentos
O sistema MUST oferecer apenas os rótulos CPF e CNPJ como origens e MUST NOT solicitar, armazenar ou exportar os números desses documentos.

#### Scenario: Lançamento sem número de documento
- **WHEN** o usuário cria um lançamento selecionando CPF ou CNPJ
- **THEN** o sistema registra apenas o rótulo selecionado, sem um campo para número do documento
