# Tasks

## 1. Fundação do backend local

- [x] 1.1 Criar o módulo Go, a estrutura `cmd/financial-control` e `internal/`, adicionar Gin e `modernc.org/sqlite`, e verificar que `go mod tidy && go build ./...` executa sem erros
- [x] 1.2 Implementar as opções `-addr` e `-db` com padrões `127.0.0.1:8080` e `financial-control.db`, e verificar iniciando o processo em segundo plano, conferindo o endereço loopback no log e encerrando-o com sucesso
- [x] 1.3 Implementar conexão SQLite com chaves estrangeiras ativas, tempo limite de ocupação e migrações embutidas idempotentes, e verificar duas inicializações consecutivas usando o mesmo banco temporário

## 2. Origens e categorias

- [x] 2.1 Implementar repositório e validação de origens e categorias, incluindo nome obrigatório, remoção de espaços externos e nomes de categorias sem duplicidade ignorando maiúsculas, e verificar com `go build ./...`
- [x] 2.2 Expor `GET /api/origins`, `PUT /api/origins/:code`, `GET /api/categories`, `POST /api/categories` e `PATCH /api/categories/:id`, e verificar com chamadas HTTP uma categoria renomeada preservando lançamentos, um saldo inicial atualizado e um nome duplicado retornando HTTP 400

## 3. Lançamentos variáveis

- [x] 3.1 Implementar criação individual somente de lançamentos variáveis, além de consulta, alteração e exclusão lógica de lançamentos, com validação de descrição, categoria, valor positivo, data, origem CPF/CNPJ, tipo receita/despesa, classe válida e situação prevista/realizada, e verificar que uma criação fixa individual é rejeitada enquanto chamadas variáveis válidas e inválidas se comportam corretamente
- [x] 3.2 Implementar `POST /api/transactions/:id/confirm` para definir valor e data efetivos em uma transação de banco, e verificar que um lançamento previsto confirma com valores diferentes e passa a entrar nos cálculos pela data efetiva

## 4. Recorrências mensais

- [x] 4.1 Implementar modelos recorrentes e a geração de ocorrências pendentes para o mês corrente e os próximos onze meses, limitando por início e fim e ajustando o dia para o último dia de meses curtos, e verificar a lista de transações geradas
- [x] 4.2 Implementar o complemento de ocorrências ausentes na inicialização sem recriar ocorrências logicamente excluídas e sem duplicar `(recurrence_id, recurrence_month)`, e verificar duas inicializações consecutivas
- [x] 4.3 Implementar edição e exclusão de recorrências com escopos `current` e `current_and_future` identificados por `from_transaction_id`, preservando ocorrências realizadas e atualizando a ocorrência pendente selecionada no escopo futuro, e verificar que alterar somente a atual não muda o futuro e que excluir futuras desativa o modelo

## 5. Painel e exportação

- [x] 5.1 Implementar `GET /api/dashboard` com receitas, despesas, saldo realizado, pendentes, saldo projetado e acumulado até o mês selecionado para `all`, CPF ou CNPJ, e verificar com dados de exemplo que 1.000 realizados menos 400 gastos mais 300 previstos resulta em 600 realizados e 900 projetados
- [x] 5.2 Implementar filtros combinados de mês, origem, tipo, classe, categoria e situação e `GET /api/transactions.csv` com UTF-8, delimitador `;` e escape correto, e verificar que o CSV contém somente os lançamentos filtrados

## 6. Interface Next.js

- [x] 6.1 Criar o projeto Next.js com TypeScript em `web/`, exportação estática para `web/out` e proxy de `/api` para o backend em desenvolvimento, e verificar `npm install && npm run build` gerando os arquivos estáticos
- [x] 6.2 Implementar a página inicial em português com layout responsivo, seleção de mês e origem, cartões de resumo, gráfico SVG dos últimos seis meses e tabela de lançamentos, e verificar a renderização em uma janela estreita e larga do navegador
- [x] 6.3 Implementar formulários de categorias, saldo inicial, criação e confirmação de lançamentos com conversão de reais para centavos, e verificar por interface e API que valores e datas efetivas são gravados corretamente
- [x] 6.4 Implementar edição e exclusão de lançamentos variáveis e o modal de escopo `Somente esta ocorrência` / `Esta e próximas ocorrências` para recorrências, e verificar os dois escopos na tabela após a operação
- [x] 6.5 Implementar controles de filtro, atualização do gráfico conforme origem e link de exportação CSV replicando os filtros ativos, e verificar o arquivo baixado contra a tabela visível

## 7. Binário único e operação

- [x] 7.1 Embutir `web/out` com `embed.FS`, servir os ativos estáticos e usar fallback para a interface sem interceptar `/api/*`, e verificar com o Node encerrado que o binário Go responde `/` e `/api/dashboard`
- [x] 7.2 Criar alvos `dev`, `build` e `run` no Makefile, gerando `bin/financial-control` com frontend e backend, e verificar `make build && ./bin/financial-control` no modo padrão
- [x] 7.3 Atualizar o `README.md` existente com pré-requisitos, desenvolvimento, build do executável único, execução e localização do banco, e verificar executando os comandos documentados

## 8. Integração final

- [x] 8.1 Executar `go vet ./...`, `go build ./...`, `npm run build` e `make build`, e verificar que todas as verificações terminam sem erros
- [x] 8.2 Executar o binário com banco temporário e percorrer o cenário completo: criar categoria, registrar receita fixa prevista em CPF, registrar despesa variável em CNPJ, confirmar com valor e data diferentes, conferir painel consolidado e por origem, exportar CSV, reiniciar o processo e conferir a persistência
