# Registros de decisão de arquitetura (ADRs)

Um ADR por decisão difícil de reverter. Um ADR aceito não é editado para mudar a decisão: uma decisão nova vira outro ADR, que marca o antigo como substituído.

| ADR | Decisão | Status |
| --- | ------- | ------ |
| [0001](0001-postgresql.md) | PostgreSQL como banco de dados | Aceito |
| [0002](0002-rest-api-openapi-scalar.md) | API HTTP REST com contrato OpenAPI exibido no Scalar | Aceito |
| [0003](0003-versioned-migrations.md) | Migrations versionadas desde o primeiro dia | Aceito |
| [0004](0004-mermaid-diagrams.md) | Diagramas em Mermaid, versionados junto do código | Aceito |
| [0005](0005-environment-configuration.md) | Configuração por variáveis de ambiente e só o ambiente DEV até o deploy | Aceito |

## Modelo

```markdown
# NNNN. Título da decisão

| Campo  | Valor                                  |
| ------ | -------------------------------------- |
| Status | Proposto, Aceito ou Substituído por NNNN |
| Data   | AAAA-MM-DD                             |

## Contexto

O problema e as forças em jogo, com links para os documentos de produto.

## Decisão

O que foi decidido, numa frase, e os detalhes que fazem parte dela.

## Alternativas consideradas

Cada uma com o motivo de não ter sido escolhida.

## Consequências

O que fica mais fácil, o que fica mais difícil e o que passa a ser obrigatório.
```
