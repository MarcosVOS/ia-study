# Endurecimento do CI

> Plan from this document. Each slice below carries its own shape - copy it, do not re-derive it.
> Status: confirmed by Marcos, 2026-11-18

## Situation

- Project: in active construction — fase 1 de 4 do MVP, 11 de 26 itens do backlog prontos, próximo item 0012. Não está no ar e não tem usuário: o piloto começa depois do item 0020 e o deploy é o item 0026.
- Decision: open — qual subconjunto dos 18 itens de melhoria entra agora. Confirmada em 2026-11-18: os seis baratos nesta rodada, Dependabot e SHA-pin depois da fase 1, enforço de merge quando o repositório virar público.
- In flight: o item 0005 do backlog é o precedente — ele criou os workflows, os nomes de job em português, o filtro de caminhos e as provas vivas de `tests/ci/`, e esta rodada se encaixa neles sem redesenhá-los. Ficam de fora, porque os itens 0025 e 0026 do backlog já são donos deles, a publicação da imagem em registry, o deploy por tag e os segredos de produção.
- At stake: revertível numa tarde — a mudança é só nos workflows e em um script de prova, e nenhuma linha de produto depende dela. A exceção é a lista de checks obrigatórios, que passa a ter uma fonte única e precisa continuar verdadeira quando o repositório virar público.

## Problem

O ADR-0019 e o item 0005 prometeram uma coisa: nenhum commit chega ao `main` sem o CI verde. O que existe cumpre a metade de cima — oito jobs filtrados por caminho, verdes em 9 minutos — e deixa a de baixo com uma pessoa: o `CLAUDE.md` manda nunca mergear um pull request com check falhando ou pendente, e isso é conferido à mão em oito checks, porque o GitHub responde `403` a branch protection em repositório privado no plano Free. A lacuna está registrada e foi aceita por decisão sua na rodada 3 de `.specs/features/ci-image/checks.md`, com o teste `main_protected` guardado esperando o repositório virar Pro ou público.

Nada trava enquanto isso continuar assim, e é por isso que a pergunta viva é sequência e não existência. O que o atraso custa são três defeitos que já estão lá e só aparecem no dia em que aparecem: nenhum job tem `timeout-minutes`, então o default de 360 minutos do GitHub deixa um Testcontainers travado consumir **18% da cota mensal** em uma execução; os testes rodam sem `-race` num produto com worker, pool de conexões e o teste de isolamento do RNF-18, que é o perfil em que a corrida aparece em produção e não no CI; e a leitura à mão de oito checks é a única coisa entre um merge de 2h da manhã e um `main` quebrado — o `main` que o `CLAUDE.md` exige sempre liberável.

Por que agora e não depois da fase 1: são 34 pull requests em 4 semanas, e cada um deles passa pela conferência manual. O custo de rodar mais quatro semanas assim é quatro semanas de `-race` não executado sobre o código de concorrência que os itens 0012 (canal de eventos) e 0015 (tarefas periódicas) vão justamente escrever.

O número que moveu a decisão: **873 minutos faturáveis nos últimos 30 dias**, contra a cota de 2.000/mês do plano Free em repositório privado — calculado da soma das durações de job das 81 execuções do período, porque a API de `timing` reporta `0` billable neste plano. Sobram da ordem de 1.100 minutos por mês, e é essa folga que paga o job de `-race` sem tocar no tempo de parede.

## Success

- Worked if: em 30 dias, nenhum pull request é mergeado com job vermelho, e conferir isso passa a ser ler dois checks em vez de oito; nenhum job passa de 20 minutos; os minutos faturáveis ficam abaixo de 1.400/mês.
- Going wrong: o `ci-ok` aparece verde num pull request cujos jobs de teste não rodaram. Esse é o falso verde, e é a única forma de esta rodada deixar o projeto pior do que estava — um check que mente é pior que oito checks lidos à mão.
- Review: quando o repositório virar público — nesse momento `test_main_protected` roda, a lista de checks obrigatórios é configurada e a entrega pendente do item 0005 fecha de verdade. Antes disso, se os minutos faturáveis passarem de 1.400/mês.

## Boundary

In: o job agregado `ci-ok`; `-race` em job irmão; o check de título em workflow próprio, com o `ci.yml` deixando de reagir a `edited`; `timeout-minutes` e `permissions` por job em todos os workflows; `workflow_dispatch` e issue na falha do Weekly.

Out:

- Dependabot e SHA-pin das actions — depois da fase 1, por decisão de 2026-11-18: geram um fluxo de pull requests recorrente que competiria com os itens 0012 a 0015.
- Scan da imagem (Trivy) — vai para o item 0026. A imagem carrega `poppler-utils` (ADR-0023) e CVE de parser de PDF é real, mas hoje ela não roda em lugar nenhum além da máquina do autor, então a exposição é zero e o alerta não teria leitor.
- Shard dos Testes Go, detecção de flaky, relatório de teste publicado e métricas DORA — condicionados; a condição de cada um está no índice de Work.
- Build-once/promote, procedência SLSA, smoke test com rollback automático e compatibilidade N-1 das migrations — os itens 0025 e 0026 do backlog já são donos. Reabrir aqui seria churn.
- Canário com análise automática — a condição que o justifica é tráfego em produção, e não há produção nem usuário.

Unchanged: os nove nomes de job atuais, que são os contextos de check; o filtro de caminhos e seus sete grupos (ADR-0019); `release.yml` chamando `ci.yml` com `all: true`; `concurrency` com `cancel-in-progress`; o `.golangci.yml` e o `depguard`; os workflows do Claude.

## Prior art

- Um gate único e mecânico sobre o merge repete em times independentes — bors no Rust, o TAP do Google, a merge queue do GitHub. Tomamos a forma e não a ferramenta: `ci-ok` é o agregado, e o enforço chega junto com o repositório público.
- A falha que todos relatam é flakiness: o Google mede 1,5% das execuções de teste como flaky e 84% das transições de resultado, e trata cada uma como bug com quarentena, não como "roda de novo". Não entra nesta rodada — 38 execuções sem flake observado — e é o que o item condicionado de flaky existe para pegar quando entrar.
- Seleção preditiva de testes (Meta) e análise automática de canário (Netflix) é o que eles fazem e nós não. A condição deles que não compartilhamos é um suíte grande o bastante para rodar tudo ser inviável e tráfego de produção para comparar; aqui o filtro de caminhos já entrega o ganho, fechando um pull request de docs em 10 segundos.

## Shape

O CI ganha um job agregado cujo resultado é função dos outros: `ci-ok` é verde exatamente quando todo job de verificação do `ci.yml` passou ou foi pulado pelo filtro de caminhos, e vermelho em qualquer outro caso, inclusive cancelamento. Isso transforma a conferência manual de oito checks num check só e dá ao repositório um único alvo para configurar como obrigatório no dia em que ele virar público. A porta é a lista de obrigatórios: ela passa a viver em dois lugares que precisam concordar — o `needs` do `ci-ok` e o `REQUIRED` das provas vivas — e sair dessa forma depois custa reconfigurar a proteção do `main` e reescrever o teste que a verifica. A alternativa mais robusta é reestruturar o `ci.yml` em workflows reusáveis, um por preocupação, para que shard, matriz e rodada noturna reaproveitem as mesmas definições; ela ganha quando o job de testes precisar de shard, o que hoje não é verdade com 9 minutos de parede e nenhum flake observado.

## Key decisions

1. **O `ci-ok` nunca pode reportar verde a partir de uma execução que não rodou os jobs.** É o modo de falha que tornaria esta rodada pior que o estado atual, e ele governa duas decisões abaixo. O `ci-ok` distingue três resultados que o GitHub trata parecido: pulado pelo filtro de caminhos conta como aprovado (ADR-0019), cancelado e falhado reprovam, e uma execução em que o job de caminhos falhou já roda tudo.

2. **O check de título sai para workflow próprio, em vez de o `ci.yml` ganhar uma condição que pula os jobs pesados num evento `edited`.** A segunda forma é mais curta e produz exatamente o falso verde da decisão 1: ao editar o título, a última execução do pull request passaria a ser uma em que os jobs de teste foram pulados, e o `ci-ok` dela seria verde sem ter testado nada. Consequência aceita: `needs` não cruza workflow, então `Título do PR` fica fora do agregado e a lista de obrigatórios tem dois nomes em vez de um.

3. **A lista de checks obrigatórios passa de oito nomes para dois: `ci-ok` e `Título do PR`.** Ela tem duas cópias que são a mesma verdade — o `needs` do `ci-ok` e o `REQUIRED` de `tests/ci/live_test.sh:18`, que `test_main_protected` compara com a proteção do `main` — e elas mudam juntas. Um job novo que não entre no `needs` do `ci-ok` deixa de ser obrigatório sem ninguém perceber, e é esse o custo de errar aqui.

4. **O enforço de merge continua pendente até o repositório virar público.** Registrado como lacuna aceita na rodada 3 de `.specs/features/ci-image/checks.md` e reafirmado em 2026-11-18; não se compra plano para resolvê-lo. Até lá a regra do `CLAUDE.md` segue humana, e o `ci-ok` é o que a torna praticável; `test_main_protected` continua esperando, sem ser executado.

5. **`-race` roda em job irmão de `Testes Go`, não dentro dele.** O recurso escasso é o tempo de parede — 543 segundos só no job de testes, 9 minutos no CI inteiro, contra o limite prático de 10 que a pesquisa de CI usa como teto de feedback — e os minutos faturáveis não são: 873 de 2.000 por mês. Pôr `-race` no job existente levaria o CI a cerca de 16 minutos; o job irmão mantém a parede e gasta a folga de cota.

6. **Todo job de todo workflow tem teto de tempo: 20 minutos para os dois de teste, 10 para os demais.** O default de 360 do GitHub é incompatível com uma cota de 2.000 minutos: um único job travado consome 18% do mês, e o pull request fica pendurado o dia inteiro.

7. **`permissions` passa a ser declarado por job, somente leitura por padrão.** O `contents: write` do release e o `issues: write` do Weekly ficam nos jobs que precisam deles, e não no topo do workflow onde todos os outros jobs os herdam.

8. **O Weekly mantém uma issue aberta, não abre uma por execução falha.** Uma vulnerabilidade que fica pendente quatro meses produziria 17 issues idênticas, e o aviso deixaria de ser lido — que é exatamente o que ele existe para evitar.

## Work

| Slice | Delivers | Status |
|---|---|---|
| [`Título do PR`](#título-do-pr) | O check de título roda em workflow próprio e o `ci.yml` não reage mais a edição de título | clear |
| [`Testes Go (race)`](#testes-go-race) | O detector de corrida roda em todo pull request que toca `api/`, em paralelo | open — 1 default taken |
| [`ci-ok`](#ci-ok) | Um check só que é verde exatamente quando todo job de verificação passou ou foi pulado | clear |
| [`timeout-minutes` e `permissions`](#timeout-minutes-e-permissions) | Nenhum job pode passar do teto nem herdar permissão de escrita que não usa | clear |
| [`Weekly`](#weekly) | A falha do scan semanal tem leitor, e a execução pode ser disparada à mão | clear |

Order: `Título do PR` → `Testes Go (race)` → `ci-ok` → `timeout-minutes` e `permissions` → `Weekly`. Os dois primeiros definem o conjunto final de jobs, e o `needs` do `ci-ok` só pode ser escrito depois disso.

Already handled by existing code: pull request só de docs → o filtro de caminhos do ADR-0019 pula os oito jobs e o CI fecha em cerca de 10 segundos; push novo sobre execução em andamento → `concurrency` com `cancel-in-progress` cancela a superada; falha do próprio job de caminhos → as condições atuais de cada job já fazem todos rodarem.

Derivable from the repository, left to the plan: nome de job em português, ordem dos steps, `node-version-file` e `cache-dependency-path`, e a forma dos scripts de prova — todos como o `ci.yml` e `tests/ci/` já os fazem.

Condicionados, fora desta rodada, com a condição que os reabre: shard dos Testes Go — quando o tempo de parede do CI passar de 12 minutos; detecção de flaky com quarentena — quando a primeira falha intermitente for observada; relatório de teste publicado — quando houver um segundo leitor dos resultados; métricas DORA — quando houver produção para medir falha de mudança.

### `Título do PR`

**Delivers** o check de título passa a viver em workflow próprio, disparado por abertura, edição, reabertura e push, e o `ci.yml` perde o evento `edited`. **Status: clear.** É o que torna possível a decisão 1: sem essa separação, o agregado pode ficar verde numa execução que pulou os testes.

| Estado | O que deve acontecer | O que o pull request mostra |
|---|---|---|
| Aberto com título fora do Conventional Commits | O check falha | `Título do PR` vermelho; os outros oito seguem o filtro de caminhos |
| Título corrigido por edição | Só o workflow de título roda de novo e passa; o resultado dos oito jobs da última execução de código permanece | `Título do PR` verde, `ci-ok` com o resultado anterior intacto |
| Título editado enquanto o CI roda | A execução do CI não é cancelada nem reiniciada | os oito jobs seguem até o fim |
| Push de código | O check de título roda junto, para que o contexto exista em toda execução | `Título do PR` presente sempre |

Alternatives considered: manter tudo no `ci.yml` e condicionar os jobs pesados a `github.event.action != 'edited'` — ganha se `needs` passasse a cruzar workflows, porque aí o agregado cobriria o título; hoje produz o falso verde da decisão 1.

### `Testes Go (race)`

**Delivers** um job irmão de `Testes Go`, com o mesmo filtro de caminhos e as mesmas dependências de sistema, rodando a suíte com o detector de corrida. **Status: open — 1 default taken.**

| Estado | O que deve acontecer | O que o pull request mostra |
|---|---|---|
| Corrida detectada | O job falha e o log nomeia os dois acessos | `Testes Go (race)` vermelho, `ci-ok` vermelho |
| Suíte limpa | O job passa; `Testes Go` segue sendo o sinal rápido | ambos verdes |
| Job travado num container | Morto no teto de 20 minutos da outra slice | vermelho, não pendurado |
| Pull request que não toca `api/` | Pulado pelo mesmo grupo `go` do filtro | pulado, e `ci-ok` conta como aprovado |

Alternatives considered: `-race` dentro do job `Testes Go` — ganha se a folga de cota desaparecer, porque aí o custo passa a ser minuto e não parede; hoje levaria o CI a cerca de 16 minutos (decisão 5). Rodada noturna em vez de por pull request — ganha se o job irmão sozinho estourar 1.400 minutos/mês, e perde o diagnóstico no pull request que introduziu a corrida.

1. A suíte roda com `-race` inteira, inclusive os pacotes que sobem container, e não só os de regra pura — default tomado porque a corrida que interessa está no worker e no pool, que são justamente os que usam container.

### `ci-ok`

**Delivers** um job que não executa nada do produto e cujo resultado é função dos nove jobs de verificação do `ci.yml` — os oito de hoje fora `Caminhos` e `Título do PR`, mais `Testes Go (race)`: verde quando todos passaram ou foram pulados pelo filtro de caminhos, vermelho em qualquer outro caso. **Status: clear.** É a porta: o `needs` dele e o `REQUIRED` das provas vivas são a mesma verdade (decisão 3).

| Estado | O que deve acontecer | O que o pull request mostra |
|---|---|---|
| Os nove jobs de verificação passam | Aprova | `ci-ok` verde |
| Um deles falha | Reprova, nomeando qual | `ci-ok` vermelho |
| Todos pulados pelo filtro (pull request só de docs) | Aprova — pulado conta como aprovado (ADR-0019) | `ci-ok` verde em cerca de 10 segundos |
| Um deles cancelado por push novo | Reprova; nunca verde | `ci-ok` vermelho ou cancelado |
| O job de caminhos falha | Os oito rodam, e o `ci-ok` reflete o resultado deles | o normal |
| Um job novo foi criado e não entrou no `needs` | O `ci-ok` fica verde sem cobri-lo — é o custo de errar a decisão 3, e o que a prova viva precisa pegar | — |

Alternatives considered: deixar a conferência nos oito checks e apenas documentá-la melhor — ganha se o repositório fosse virar público nesta semana, porque aí a proteção do `main` poderia listar os oito nomes direto e o agregado seria uma indireção a mais.

### `timeout-minutes` e `permissions`

**Delivers** todo job de `ci.yml`, `release.yml` e `weekly.yml` com teto de tempo e com permissão declarada no próprio job, somente leitura por padrão. **Status: clear.**

| Estado | O que deve acontecer | O que se vê |
|---|---|---|
| Job termina normalmente | Nada muda | igual a hoje |
| Job travado | Cancelado no teto: 20 minutos nos dois de teste, 10 nos demais | vermelho dentro do teto, e a cota preservada |
| Job que precisa escrever | Mantém a permissão de escrita no próprio job — o release criando a Release, o Weekly abrindo issue | igual a hoje |
| Demais jobs | Perdem o `pull-requests: read` herdado do topo, que nenhum deles usa | igual a hoje |

### `Weekly`

**Delivers** o scan semanal de vulnerabilidades passa a poder ser disparado à mão e, na falha, a ter leitor. **Status: clear.**

| Estado | O que deve acontecer | O que se vê |
|---|---|---|
| Vulnerabilidade nova publicada sem mudança no código | O job falha e uma issue é aberta nomeando-a | uma issue, não um e-mail silencioso |
| A mesma vulnerabilidade segue pendente na semana seguinte | Nenhuma issue nova; a aberta permanece (decisão 8) | uma issue só |
| Execução limpa | Nada acontece; issue aberta de uma falha anterior não é fechada automaticamente | nada |
| Execução pedida à mão | Roda igual à agendada | resultado na hora |

## Sources

- `docs/adr/0019-github-actions-ci.md` — os nove jobs, o filtro de caminhos, a regra de que job pulado conta como aprovado e a promessa de que nada chega ao `main` sem CI verde.
- `docs/backlog/0005-fundacao-ci-e-imagem.md` — a entrega que inclui o `main` protegido com checks obrigatórios, e que esta rodada deixa pendente de propósito.
- `docs/backlog/0025-decisao-hospedagem.md` e `docs/backlog/0026-deploy-em-producao.md` — donos de publicar imagem em registry, deploy por tag e segredos de produção, que por isso ficam fora daqui.
- `.specs/features/ci-image/checks.md` — a lacuna aceita de branch protection (rodada 3) e o `main_protected` guardado para quando o repositório for Pro ou público.
- `CLAUDE.md` — a regra humana de nunca mergear com check falhando ou pendente, que o `ci-ok` torna praticável.
- [GitHub Docs — protected branches por plano](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/managing-a-branch-protection-rule) — por que o enforço espera o repositório público.
- [DORA — Continuous Integration](https://dora.dev/capabilities/continuous-integration/) — o teto de cerca de 10 minutos de feedback que sustenta a decisão 5.
- [Software Engineering at Google, cap. 23](https://abseil.io/resources/swe-book/html/ch23.html) e [State of CI Testing](https://research.google.com/pubs/archive/45880.pdf) — flakiness como bug com quarentena, e os 1,5% que calibram o item condicionado.
- [Meta — Predictive Test Selection](https://research.facebook.com/publications/predictive-test-selection/) e [Netflix — Kayenta](https://netflixtechblog.com/automated-canary-analysis-at-netflix-with-kayenta-3260bc7acc69) — as práticas cuja condição este projeto não compartilha.
- [bors, Google TAP e merge queues](https://graphite.dev/blog/bors-google-tap-merge-queue) — a forma do gate único que o `ci-ok` copia.
