# To-do: documentação antes de inicializar o projeto

Ordem = dependência. Cada item depende dos anteriores; voltar para ajustar um anterior é esperado.
"Pronto quando" é o critério para marcar o checkbox.

## 1. Problema e escopo (o quê e por quê)

- [x] **PRD / documento de visão** — `docs/prd.md`
  Pronto quando: diz o problema, para quem, o que o usuário faz hoje em vez disso, métrica de sucesso e **não-objetivos** (o que fica de fora).
- [x] **Glossário (linguagem ubíqua)** — `docs/glossary.md`
  Pronto quando: cada termo do domínio tem uma definição e **um só nome**; sinônimos proibidos listados. Começa aqui e cresce com os demais.
- [x] **Casos de uso e user stories** — `docs/user-stories.md`
  Pronto quando: cada funcionalidade tem um caso de uso enxuto (passos na ordem, cada passo apontando para uma story, sem repetir regras) e cada story tem ator, objetivo e critérios de aceite, incluindo estados não felizes (vazio, erro, sem permissão, abandono).
- [x] **Roadmap** — `docs/roadmap.md`
  Pronto quando: as stories estão agrupadas em fases (MVP → próximas), com o que cada fase desbloqueia.
- [x] **Wireframes / fluxo de telas** — `docs/wireframes.md` (links para Excalidraw/Figma)
  Pronto quando: cada story do MVP tem as telas que percorre, a ação que leva de uma tela à outra e os estados de cada tela (carregando, vazio, erro, sucesso). Baixa fidelidade: caixas e setas, sem cor nem estilo.
- [x] **Requisitos funcionais** — `docs/requirements.md#funcionais`
  Pronto quando: cada RF aponta para a(s) story(ies) que o originam. RF sem story é escopo inventado.
- [x] **Requisitos não funcionais** — `docs/requirements.md#nao-funcionais`
  Pronto quando: cada RNF tem número (latência, disponibilidade, volume, custo). LGPD completa fica para depois do MVP; o básico de segurança (ver `docs/prd.md`) entra no MVP. "Rápido" não conta.

## 2. Domínio (as coisas, as regras e as decisões que criam tabelas)

- [x] **Modelo de domínio** — `docs/domain-model.md`
  Pronto quando: entidades, relacionamentos e invariantes usam exatamente os termos do glossário.
- [ ] **ADRs transversais** — `docs/adr/0001-*.md`
  Pronto quando: estão decididas as escolhas que criam tabelas sem aparecer em nenhum RF. O banco (PostgreSQL), porque as demais dependem dele. Autenticação (sessão no servidor → `sessions`; JWT → talvez `refresh_tokens`; login social → contas vinculadas), e também arquivos e notificações, se existirem no MVP. Fila e worker: precisa no MVP? Se sim, onde roda (dentro do Postgres → tabela `jobs`; serviço à parte → container a mais).
- [ ] **Diagramas de sequência** — junto à story/feature que descrevem
  Pronto quando: existe um para cada fluxo crítico do MVP (cadastro, login, logout, recuperar senha, a operação principal) e cada passo diz o que lê e o que grava. Fluxos com fila mostram o passo assíncrono (API publica → worker consome → grava). Não um por endpoint.
- [ ] **Modelo de dados / ERD** — `docs/data-model.md`
  Pronto quando: tabelas, chaves e cardinalidades em diagrama (Mermaid), **toda leitura/escrita dos diagramas de sequência tem uma tabela**, e a lista de tabelas esquecidas foi respondida com sim/não para o MVP: sessões/refresh tokens, tokens de reset de senha e verificação de e-mail, papéis e permissões, arquivos, notificações, log de auditoria, configurações do usuário.
- [ ] **Dicionário de dados** — `docs/data-model.md#dicionario`
  Pronto quando: cada coluna tem tipo, nulabilidade, regra e origem. Fica junto do ERD para não divergir.
- [ ] **Inventário de endpoints (mapa tela → API)** — `docs/api-map.md`
  Tabela: tela | gatilho | método | rota | envia | recebe | story. Para cada tela dos wireframes: o que ela mostra vira `GET`, o que o usuário muda vira `POST`/`PATCH`/`DELETE`.
  Pronto quando: cada bloco de dados e cada ação dos wireframes tem uma linha; cada linha aponta para uma story; cada estado da tela (vazio, erro, sem permissão) tem uma resposta da API que o sinaliza; as rotas usam os nomes do glossário; telas que mostram o mesmo recurso compartilham o mesmo endpoint.

## 3. Arquitetura (o como)

- [ ] **Arquitetura** — `docs/architecture.md`
  Pronto quando: contexto, componentes, fronteiras e stack escolhida, cada escolha relevante linkada a um ADR, e existe o **diagrama de containers** (C4 nível 2, em Mermaid) respondendo:
  1. quem roda separado (API, worker, Postgres, fila…), o papel de cada um e como sobe no DEV;
  2. como cada um conversa com o outro: síncrono (HTTP, SQL) ou assíncrono (fila);
  3. o que vai para a fila e por quê: lista de jobs, cada um com motivo (demora, precisa de retry, não pode travar a resposta). Nenhum job com motivo = sem fila nem worker no MVP;
  4. integrações externas: o que entra e o que sai do sistema (APIs de terceiros, e-mail, storage). O fluxo interno do dado já está nos diagramas de sequência.
- [ ] **ADRs restantes** — `docs/adr/NNNN-*.md`
  Pronto quando: existe um ADR por decisão difícil de reverter que ainda falta (linguagem, contrato da API gerado do código ou escrito antes, exibido no Scalar). Antes de iniciar: só as que bloqueiam o setup. Hospedagem vira ADR quando existir ambiente além do DEV.
- [ ] **Como rodar localmente** — seção no `readme.md`
  Pronto quando: alguém que acabou de clonar consegue subir o ambiente DEV só seguindo o texto (dependências, variáveis do `.env`, comando de start).

## Sob demanda (não bloqueia o início)

- [ ] **RFCs** — `docs/rfc/NNNN-*.md`
  Só quando uma decisão é de alto impacto e ainda está nebulosa. Uma RFC aprovada costuma virar um ADR.

## Notas

- RF e user stories se sobrepõem. Se as stories tiverem critérios de aceite bons, os RF podem ser só um índice delas.
- ERD e dicionário de dados ficam no mesmo arquivo de propósito: separados, divergem.
- Diagramas em Mermaid, versionados junto do código.
- O `api-map.md` é o planejamento e o OpenAPI (exibido no Scalar) é o contrato. Se o contrato for gerado do código, o mapa vira checklist da implementação; se for escrito antes, vira o esqueleto do `openapi.yaml`.
- Uma tabela ainda vai aparecer durante a implementação, e isso é normal. Para ficar barato: migrations desde o primeiro dia e ERD atualizado no mesmo commit da migration.
