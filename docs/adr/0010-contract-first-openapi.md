# 0010. Contrato OpenAPI escrito antes do código

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O ADR-0002 definiu a API REST com um contrato OpenAPI exibido no Scalar, e deixou em aberto se o contrato é gerado do código ou escrito antes. O back-end é em Go (ADR-0009) e o front-end em TypeScript (ADR-0011): os dois lados precisam dos mesmos tipos. O `docs/api-map.md` planeja as rotas tela por tela antes de qualquer código.

## Decisão

- **O contrato é escrito antes**, num arquivo `openapi.yaml` versionado, a partir do `docs/api-map.md`. Nenhuma rota existe no código sem estar no contrato.
- **O back-end gera as interfaces do servidor a partir do contrato** com `oapi-codegen`: o código Go implementa as interfaces geradas, e uma rota fora do contrato não compila.
- **O front-end gera os tipos e o cliente a partir do mesmo arquivo** com `openapi-typescript` e `openapi-fetch`.
- O contrato usa **OpenAPI 3.0**, a versão que o `oapi-codegen` suporta por completo.
- O Scalar exibe o mesmo `openapi.yaml`.
- O build confere se o código gerado está igual ao que o contrato gera; diferença é erro.

## Alternativas consideradas

- **Contrato gerado do código Go (`huma` e similares).** Menos um arquivo para manter, mas o front-end só tem contrato depois que o back-end existe, e mudar uma rota em Go muda o contrato sem ninguém perceber.
- **Sem geração de código, só o contrato como documentação.** O contrato e o código divergem na primeira mudança apressada.

## Consequências

- Mudar uma rota começa pelo `openapi.yaml`; o compilador mostra o que falta nos dois lados.
- Mudanças no contrato são revisadas num diff, como qualquer código.
- O `docs/api-map.md` vira o esqueleto do `openapi.yaml`.
- Recursos do OpenAPI 3.1 ficam fora enquanto o `oapi-codegen` não os suportar.
