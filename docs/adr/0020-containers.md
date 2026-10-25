# 0020. Containers: dependências no Docker Compose, aplicação direto na máquina no DEV

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

O uso de containers aparece em vários ADRs sem ter sido decidido: o MinIO roda como container no DEV (ADR-0007), existe um arquivo que sobe o ambiente DEV (ADR-0016), e os testes e o CI usam Docker (ADR-0017, ADR-0019). O worker de PDFs vai precisar do Poppler para o `pdftotext`, se o ADR de extração o confirmar (ADR-0009). A hospedagem ainda não foi escolhida (ADR-0005), mas a imagem da aplicação precisa existir antes do deploy.

## Decisão

| Onde | O quê | Como |
| ---- | ----- | ---- |
| **DEV: dependências** | PostgreSQL, MinIO e servidor SMTP local (Mailpit) | **Docker Compose** na raiz do repositório (ADR-0016). Um comando sobe tudo, com volumes para os dados sobreviverem a um reinício. O PostgreSQL usa a versão 18, fixa, a mesma de produção. |
| **DEV: aplicação** | `api`, os dois `worker` (ADR-0008) e `web` | **Direto na máquina**, com `go run` e o servidor do Vite, para recarregar o código na hora e depurar sem configuração extra. |
| **Testes e CI** | PostgreSQL e MinIO | Containers temporários do Testcontainers (ADR-0017), com as mesmas versões do Compose. |
| **Imagem da aplicação** | `api` e `worker`, numa imagem só (um módulo Go, ADR-0009), com o Poppler | **Dockerfile em vários estágios**: compila o Go numa imagem de build e copia só os binários para uma imagem final pequena. O executável (`api` ou `worker`) é escolhido ao iniciar o container. O CI constrói a imagem em todo PR que muda `api/`, mas só a publica num registry quando a hospedagem for decidida. |
| **Front-end em produção** | Os arquivos estáticos do build (ADR-0011) | **Sem imagem própria.** Como e onde são servidos é decidido com a hospedagem, respeitando o mesmo site da API (ADR-0006). |

O Compose tem dois *profiles* opcionais, fora do modo do dia a dia:

- `app`: sobe a `api` e os dois workers em containers, a partir da imagem acima, para testar a imagem antes do deploy;
- `observability`: sobe o `grafana/otel-lgtm` (ADR-0015), para ver métricas, traces e logs no Grafana.

Os serviços do Compose usam os health checks do ADR-0015 para saber quando cada um está pronto.

## Alternativas consideradas

- **Tudo em container no DEV.** A máquina só precisaria do Docker e o ambiente seria idêntico para qualquer pessoa, mas o recarregamento automático dentro do container (`air` para o Go, volume montado para o Vite) deixa o ciclo de mudança mais lento, principalmente no macOS, e o debugger precisa de configuração extra.
- **Dependências instaladas direto na máquina.** Sem Docker no DEV, mas a versão do PostgreSQL e a configuração do MinIO variariam de máquina para máquina, e os testes já precisam de Docker de qualquer forma.
- **Uma imagem para a `api` e outra para o `worker`.** Imagens menores, mas o Poppler só faz falta no worker, e duas imagens do mesmo módulo dobram o build sem ganho no volume do MVP.

## Consequências

- O DEV precisa de Docker, Go e Node.js instalados; a seção "Como rodar localmente" do `readme.md` lista as versões.
- As versões do PostgreSQL e do MinIO ficam fixas num só lugar e são as mesmas no Compose, nos testes e em produção.
- O job de CI que constrói a imagem entra na lista do ADR-0019 quando o Dockerfile existir.
