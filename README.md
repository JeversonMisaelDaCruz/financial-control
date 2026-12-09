# Financial Control

Sistema local e simples para acompanhar receitas e despesas de CPF e CNPJ em uma visão consolidada ou separada.

## Tecnologias

- Backend em Go com Gin
- Banco SQLite em arquivo local
- Frontend Next.js com TypeScript, exportado como site estático e servido pelo binário Go

## Pré-requisitos

- Go instalado
- Node.js e npm instalados
- Make instalado

## Executar em desenvolvimento

```bash
make dev
```

O comando inicia o backend em `http://localhost:8080` e o frontend Next em `http://localhost:3001`. No modo de desenvolvimento, o frontend encaminha as chamadas de `/api/*` para o backend.

## Gerar o executável único

```bash
make build
```

O build gera:

```text
bin/financial-control
```

O binário contém backend, frontend estático e migrações do banco.

## Executar o sistema

```bash
./bin/financial-control
```

Abra `http://localhost:8080` no navegador.

Para alterar endereço ou banco:

```bash
./bin/financial-control -addr 127.0.0.1:8080 -db /caminho/financial-control.db
```

Por padrão, o arquivo `financial-control.db` fica ao lado do executável. Os dados permanecem locais e a aplicação escuta somente no loopback, sem exigir login, nuvem ou conexão externa.

## Uso

- Cadastre categorias e saldos iniciais de CPF/CNPJ.
- Registre receitas e despesas variáveis.
- Crie receitas e despesas fixas como recorrências mensais.
- Confirme valores previstos com valor e data efetivos.
- Acompanhe resumo realizado, projeção, saldo acumulado e gráfico dos últimos seis meses.
- Filtre lançamentos e exporte o resultado para CSV.
