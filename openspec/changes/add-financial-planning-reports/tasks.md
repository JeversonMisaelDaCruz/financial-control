# Tasks

## 1. Migração e base de planejamento

- [x] 1.1 Adicionar migração idempotente para `budgets`, `savings_goals` e índices, e verificar aplicando-a duas vezes em um banco temporário
- [x] 1.2 Implementar modelos, validações e persistência de orçamentos e metas, e verificar duplicidade por mês/categoria/origem com chamadas HTTP

## 2. Gestão avançada de recorrências

- [x] 2.1 Implementar `PATCH /api/recurrences/:id/status` para pausar e reativar sem apagar realizadas, e verificar que a reativação complementa ocorrências ausentes
- [x] 2.2 Implementar `PUT /api/recurrences/:id` para editar início, fim, dia e valor preservando realizadas e ajustando futuras, e verificar extensão e redução do período
- [x] 2.3 Implementar prévia de seis ocorrências e detecção de modelos equivalentes com sobreposição, e verificar ajuste para mês curto e resposta de duplicidade
- [x] 2.4 Adicionar edição completa, pausar/reativar, prévia e confirmação de duplicidade na interface, e verificar os fluxos no navegador

## 3. Orçamentos e metas

- [x] 3.1 Implementar cálculo de consumo, restante, percentual e estados normal/atenção/excedido, e verificar limites de 40%, 80% e acima de 100%
- [x] 3.2 Implementar cálculo de progresso da meta com saldo realizado e valor restante ou conclusão, e verificar meta parcial e atingida
- [x] 3.3 Implementar `GET /api/planning`, criação/alteração/exclusão de orçamentos e salvamento de metas, e verificar visões CPF, CNPJ e consolidada
- [x] 3.4 Criar a área Planejamento com cartões, barras de consumo e formulários, e verificar no navegador a atualização após novas despesas

## 4. Relatórios financeiros

- [x] 4.1 Implementar série mensal de até doze meses, dez maiores despesas, categorias dominantes com percentuais e comparação CPF × CNPJ, e verificar ordenação e totais com dados conhecidos
- [x] 4.2 Implementar `GET /api/reports.csv` usando as mesmas consultas e proteção contra fórmulas, e verificar que o arquivo reproduz os valores exibidos
- [x] 4.3 Criar a área Relatórios com evolução, ranking, categorias, comparação e exportação, e verificar o resultado no navegador

## 5. Integração

- [x] 5.1 Executar `go vet ./...`, `go test ./...`, `npm run build` e `make build`, e verificar que terminam sem erros
- [x] 5.2 Executar um cenário completo com recorrência, orçamento, meta e relatório em banco temporário, verificando persistência após reinício e ausência de exceções JavaScript
