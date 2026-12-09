# Spec Delta

## Purpose

Permite executar o sistema financeiro como uma aplicação local autocontida, sem instalar serviços externos ou iniciar frontend e backend separadamente.

## ADDED Requirements

### Requirement: Iniciar aplicação local em um único executável
O sistema MUST iniciar a interface e a API a partir de um único executável, sem exigir processos locais adicionais para servir o frontend.

#### Scenario: Inicialização simples
- **WHEN** o usuário executa o binário da aplicação
- **THEN** a interface e a API ficam disponíveis em uma porta local informada pela aplicação

### Requirement: Restringir acesso à rede local
O sistema MUST responder somente em uma interface de loopback por padrão, impedindo acesso externo à aplicação sem configuração explícita.

#### Scenario: Acesso externo bloqueado por padrão
- **WHEN** o executável é iniciado com a configuração padrão
- **THEN** outro dispositivo da rede não consegue acessar a interface ou a API

### Requirement: Persistir dados em arquivo local
O sistema MUST armazenar receitas, despesas, categorias, recorrências e saldos iniciais em um arquivo local que permanece disponível após reinicializações.

#### Scenario: Dados preservados após reiniciar
- **WHEN** o usuário cria lançamentos, encerra a aplicação e a inicia novamente
- **THEN** os lançamentos e categorias anteriores continuam disponíveis

### Requirement: Servir interface e API no mesmo aplicativo
O sistema MUST disponibilizar a interface Next.js compilada e os endpoints da API pelo mesmo servidor local, sem exigir um servidor web separado.

#### Scenario: Interface consome a API local
- **WHEN** o usuário abre a interface pelo endereço local
- **THEN** as telas obtêm e enviam dados pela API servida pelo mesmo aplicativo

### Requirement: Operar sem dependência de serviços externos
O sistema MUST funcionar com os dados locais mesmo sem conexão com internet, nuvem ou serviços de terceiros.

#### Scenario: Funcionamento offline
- **WHEN** a máquina está sem acesso à internet
- **THEN** o usuário continua podendo consultar e registrar lançamentos locais
