# 0011. Front-end em Svelte com TypeScript e Vite, como SPA

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O front-end tem as 13 telas e os 8 modais de `docs/wireframes.md` e consome a API REST (ADR-0002) pelo contrato OpenAPI (ADR-0010). A sessão de login usa um cookie `SameSite=Lax` (ADR-0006), então o front-end e a API precisam ficar no mesmo site. O back-end é em Go (ADR-0009) e não renderiza HTML.

## Decisão

- **Svelte, com TypeScript, sobre o Vite.**
- **SvelteKit em modo SPA:** `adapter-static`, sem renderização no servidor. O SvelteKit cuida das rotas das telas; o build gera arquivos estáticos, e não existe servidor Node em produção.
- O cliente da API é o gerado do contrato (ADR-0010).
- **Mesmo site:** no DEV, o servidor do Vite repassa as chamadas `/api` para o Go. Em produção, o front-end e a API ficam sob o mesmo domínio; como, é decidido com a hospedagem.

## Alternativas consideradas

- **React.** Ecossistema e material de referência maiores. Foi preterido pelo Svelte, que pede menos código por tela.
- **Vue.** Também se integra bem ao Vite, com ecossistema intermediário; não trouxe vantagem sobre o Svelte para estas telas.
- **Svelte sem SvelteKit, com uma lib de rotas.** Menos dependências, mas as rotas, o carregamento de dados por tela e o redirecionamento para o login (Convenções das stories) teriam de ser montados à mão.
- **HTML renderizado pelo Go (`templ` com `htmx`).** Um deploy só, mas a API REST do ADR-0002 perderia a razão de existir.

## Consequências

- O DEV precisa de Node.js para o Vite e o build do front-end; produção, não.
- Os recursos de servidor do SvelteKit (rotas de API, renderização no servidor) não são usados: toda regra fica na API Go.
- O redirecionamento para o login e a volta à tela pretendida (RF-05) ficam no front-end, a partir da resposta "não autenticado" da API.
