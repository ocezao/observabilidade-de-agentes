# Observabilidade de agentes

Uma chamada de ferramenta pode falhar e ainda deixar um rastro útil para diagnóstico sem gravar a pergunta do usuário, os parâmetros da ferramenta ou a mensagem de erro integral. Este projeto instrumenta eventos de agentes de programação e reúne telemetria em uma pilha local.

## Arquitetura

A CLI em Go converte eventos de hooks em spans OTLP. O OpenTelemetry Collector encaminha métricas para o Prometheus e grava logs e traces no ClickHouse. O Grafana consulta essas bases. Os painéis em [grafana/dashboards](grafana/dashboards) cobrem sessões, sequência de eventos, consumo de tokens e traces do Cursor.

```mermaid
flowchart LR
    A[Hook do agente] --> B[CLI agentobs]
    B --> C[Mascaramento]
    C --> D[Collector OTLP]
    D -->|Métricas| E[Prometheus]
    D -->|Logs e traces| F[ClickHouse]
    E --> G[Grafana]
    F --> G
```

## Mudanças desta versão

- O hook sanitiza os dados antes de construir atributos comuns e específicos. O caminho de transcrição, os valores de entrada e saída, o diretório de execução e o texto de falhas entram no mascaramento.
- O modo protegido omite o evento bruto, inclusive campos adicionais de formato desconhecido. A falha de ferramenta preserva o status de erro e o nome da ferramenta para diagnóstico.
- Novas configurações usam mascaramento por padrão. O Compose principal restringe as portas a `127.0.0.1`, desativa o administrador anônimo e exige senha para o Grafana.

## Instalação e uso

Use Go 1.25 ou superior. Execute na raiz do repositório, em um terminal POSIX.

```sh
git clone https://github.com/ocezao/observabilidade-de-agentes.git
cd observabilidade-de-agentes/cli
go mod download
go mod verify
go test -v ./internal/cursorhook
go build -o agentobs ./cmd/agentobs
./agentobs --help
cd ..
```

Para iniciar a pilha, instale Docker com Compose v2. Copie `.env.example` para `.env` e preencha `GRAFANA_ADMIN_PASSWORD` com uma senha local. Na primeira inicialização, acesse o Grafana em http://localhost:3000 com o usuário `admin`.

```sh
docker compose config -q
docker compose up -d
./cli/agentobs status
```

Para enviar um evento sintético pelo hook, configure o ambiente do processo da CLI. O arquivo `.env` do Compose e o ambiente da CLI têm escopos diferentes.

```sh
export CURSOR_OTEL_MASK_PROMPTS=true
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
echo '{"hook_event_name":"postToolUseFailure","tool_name":"consulta","error":"exemplo"}' | ./cli/agentobs cursor-hook
```

Procure o evento no painel de traces. O teste automatizado verifica o código de erro e a remoção do texto sensível no span anterior à exportação.

## Validação e limites

O build da CLI, a verificação dos módulos e os dois testes de privacidade passaram no Windows, incluindo cinco tipos de evento. A suíte completa (`go test ./...` dentro de `cli`) apresentou quatro falhas no pacote de memória relacionadas a permissões Unix, arquivo sem leitura e caminho absoluto. A [execução em Linux](https://github.com/ocezao/observabilidade-de-agentes/actions/runs/49118796143) passou em todos os pacotes, incluindo o de memória, e validou o build da CLI e a configuração do Compose. A pilha Docker e o envio real de spans ficaram fora do ensaio local.

A proteção cobre o caminho de hooks da CLI. IDs de correlação, nome do modelo e da ferramenta ainda podem identificar atividade. Revise esses campos e as políticas de retenção antes de usar dados reais. Fontes que enviam OTLP diretamente ao Collector precisam de controles próprios. Um arquivo de configuração existente pode definir `CURSOR_OTEL_MASK_PROMPTS=false` e reativar a coleta bruta.

## Origem, licença e manutenção

Adaptação independente de [anonalabs/agent-observability](https://github.com/anonalabs/agent-observability), a partir do [commit 15f85a9](https://github.com/anonalabs/agent-observability/commit/15f85a9fabe4df3b402f17f68576476423095702). O histórico da branch de origem e o aviso de copyright de Anona Labs estão preservados. Distribuição sob a [licença MIT](LICENSE). Ao redistribuir cópias ou partes substanciais, inclua o aviso de copyright e o texto da licença.

**Mantenedor da adaptação** — Cesar Augusto Machado · [GitHub](https://github.com/ocezao) · [LinkedIn](https://www.linkedin.com/in/cesarmachadoia/)

Desenvolvimento assistido por IA. As mudanças desta versão estão descritas acima e registradas nos commits posteriores à base original.
