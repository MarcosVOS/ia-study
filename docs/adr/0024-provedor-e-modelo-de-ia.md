# 0024. Provedor e modelo de IA para gerar as questões

| Campo  | Valor                         |
| ------ | ----------------------------- |
| Status | Aceito  |
| Data   | 2026-11-25 |

## Contexto

É a pendência de `docs/architecture.md#pendências` que bloqueia o adaptador `ai` e as vagas do worker de questões (ADR-0008), e o item 0016 do backlog é o spike que a responde.

**A pergunta:** qual provedor e modelo gera, a partir do texto das páginas extraído como o ADR-0023 decidiu, questões no formato que a validação exige — 4 alternativas, um gabarito, explicação e uma página citada que existe — dentro do custo do RNF-14 e do tempo do RNF-03.

Os dois tetos que decidem:

| Requisito | 5 questões | 10 questões | 20 questões |
| --------- | ---------- | ----------- | ----------- |
| RNF-03 (tempo, p95, da confirmação à primeira questão) | 30 s | 60 s | 120 s |
| RNF-14 (custo de IA por sessão `new`) | R$ 0,25 | R$ 0,50 | R$ 1,00 |

E o risco que o PRD chama de principal: **qualidade das questões**. "Se o gabarito errar com frequência, ou a citação apontar para o trecho errado, nada mais no produto importa." Nenhum SDK resolve isso — só leitura.

### O tamanho da entrada, medido

O custo de entrada é o texto das páginas, e ele varia muito mais entre PDFs do que entre modelos. Medido com `pdftotext` sobre a amostra real:

| PDF | Páginas | Caracteres | ≈ tokens |
| --- | ------- | ---------- | -------- |
| Deck da disciplina do piloto | 54 | 18.468 | ~5.300 |
| Deck da disciplina do piloto | 46 | 21.867 | ~6.250 |
| Notas de aula, texto corrido | 67 | 172.327 | **~49.000** |
| Mediana dos 13 PDFs reais | — | ~8.400 | ~2.400 |

**O canto que decide é o PDF denso com 20 questões**, não "20 questões". Um deck custa quase nada de entrada; as notas de aula custam oito vezes todos os decks somados. Um spike que medisse só os decks aprovaria um modelo que estoura o RNF-14 no primeiro aluno que enviar apostila.

## Método

Fixado **antes** de medir, para os números serem auditáveis e o método não ser desenhado em volta do resultado.

### Amostra

Dois PDFs de `tmp/samples/reais/`, os extremos da tabela acima:

- `Aula1UA2QualidadedeSoftware20262_20260907111616.pdf` — deck da disciplina do piloto, 46 páginas, caso típico.
- `ufes-falbo-notas-es.pdf` — notas de aula, 67 páginas, texto corrido, pior caso de entrada.

O texto é extraído pelo mesmo caminho do produto (`pdftotext -enc UTF-8 -eol unix`, ADR-0023), não por um extrator do harness: o spike mede o que o produto vai mandar.

### Candidatos

Nível médio dos três provedores, mais um econômico como piso. O nível de topo foi **eliminado pela aritmética antes de qualquer chamada**: a US$ 10/50 por milhão, o PDF denso com 20 questões custa R$ 3,85, quase quatro vezes o teto do RNF-14.

Os ids abaixo foram confirmados contra a API de cada provedor, não contra páginas de
preço de terceiros: o rascunho deste ADR listava `gpt-6.1-sol` e `gemini-3.1-pro`, e a
conta respondeu que existe um `gpt-6.2-sol` mais novo na mesma faixa e que
`gemini-3.1-pro` não existe.

| Nível | Modelo | Por que está na lista |
| ----- | ------ | --------------------- |
| Médio | `claude-sonnet-5-5` | US$ 2/10 por milhão |
| Médio | `gpt-6.2-sol` | mesma faixa; o mais novo da linha Sol que a conta alcança |
| Médio | `gemini-4-neon` | mesma faixa; preço promocional até 30/11/2026, o que o ADR tem de registrar. O `gemini-4-carbon` da mesma família respondeu 504 em duas tentativas e fica de fora |
| Econômico | `gemini-3.8-flash` | US$ 0,75/3,75; preço promocional até 31/12/2026 |
| Econômico | `claude-haiku-5-5` | US$ 0,10/0,50; se já gerar questão aceitável, o custo deixa de ser restrição |

### O pedido

**O mesmo prompt e o mesmo esquema para os quatro.** Prompt diferente por provedor mede a redação do prompt, não o modelo.

A forma da questão é imposta por JSON Schema — tool use com `strict`, ou saída estruturada, conforme o SDK de cada um —, nunca por análise de texto:

```
questao:
  enunciado: string
  alternativas: [{ rotulo: "a"|"b"|"c"|"d", texto: string }]  // exatamente 4
  gabarito: "a"|"b"|"c"|"d"
  explicacao: string
  pagina_citada: integer
```

### As execuções

Por modelo e por PDF: 5, 10 e 20 questões. São **24 execuções** (4 modelos × 2 PDFs × 3 quantidades), cada uma repetida **3 vezes** — o p95 do RNF-03 não se mede com uma amostra, e os modelos não são determinísticos.

### O que é medido

**Automático, em toda execução:**

| Medida | Como |
| ------ | ---- |
| Custo | tokens de entrada e saída que a própria API reporta, multiplicados pelo preço da página oficial do provedor, com a data da consulta e a cotação do dólar registradas no ADR |
| Tempo | relógio de parede, do envio à resposta completa |
| Forma | o esquema foi respeitado: 4 alternativas, um gabarito entre elas, explicação não vazia |
| Citação existe | `pagina_citada` está entre 1 e o número de páginas do PDF — barato e automático |

**Humano, numa subamostra fixada:** a execução de 10 questões de cada PDF, por modelo — **20 questões por modelo, 80 no total**. Para cada questão, três marcas:

- **gabarito certo?** a alternativa marcada é de fato a correta;
- **citação sustenta?** a página citada contém o que a questão cobra (existir não basta);
- **questão aproveitável?** enunciado sem ambiguidade e alternativas que não se repetem.

É trabalho de leitura e é o ponto do spike: é a única medida que fala do risco principal do PRD.

### Falhas transitórias

Medir provedor sob carga não é determinístico, e tratar a primeira falha como veredito é
erro de método. Numa tarde de testes do harness apareceram: 503 "high demand" três vezes
seguidas no mesmo modelo que depois funcionou, 504 "deadline expired" duas vezes, uma
conexão derrubada depois de meia hora pendurada, e um 429 `limit: 0` que não se repetiu.

Por isso:

- **Toda chamada tem limite de tempo de 5 minutos**, bem acima dos 120 s do pior caso do
  RNF-03. Sem isso, uma conexão travada é registrada como tempo de geração — foi o que
  aconteceu na primeira tentativa com o Gemini.
- **Até 3 tentativas por execução**, com espera crescente, e só para erros transitórios
  (429, 503, 504, rede). Um 404 ou um erro de esquema não é retentado: é resultado.
- **O número de tentativas é registrado por execução.** Num spike que mede tempo, quantas
  vezes foi preciso tentar **é** um resultado, e um provedor que precisa de três tentativas
  para responder não é equivalente a um que responde de primeira.
- **O tempo medido é o da tentativa que respondeu**, não a soma das esperas — mas a
  tabela final mostra as duas colunas, porque o aluno espera a soma.

### Quando para

O spike termina quando, para os quatro candidatos, existirem: custo e tempo das 24 execuções, as três marcas das 80 questões lidas, e a comparação contra os tetos do RNF-03 e do RNF-14. **Nenhum ajuste de prompt depois de começar a medir** — melhorar o prompt de um candidato e não dos outros é o que transforma comparação em preferência. Se o prompt se mostrar ruim para todos, a medição recomeça do zero com o prompt novo, e o ADR registra as duas rodadas.

### Onde o harness mora

`tmp/`, descartável e fora do git, como o spike 0010 fez. Nada do harness entra no produto: o adaptador `ai` é do item 0017.

## Decisão

**`claude-haiku-5-5` da Anthropic como provedor primário, `gpt-6.2-sol` da OpenAI como
reserva.** Dois provedores diferentes, porque uma reserva dentro da mesma conta não
protege contra o provedor cair — e proteger disso é o que o RNF-12 (≤ 5% de falha na
geração por semana) exige, já que a arquitetura só previa "até 3 tentativas pela fila",
todas no mesmo lugar.

### Os números que decidiram

Noventa execuções, 5 candidatos × 2 PDFs reais × 5/10/20 questões × 3 repetições. Pior
caso de cada célula:

| | 5 questões | 10 questões | 20 questões |
| --- | --- | --- | --- |
| **Teto RNF-03** | 30 s | 60 s | 120 s |
| **Teto RNF-14** | R$ 0,25 | R$ 0,50 | R$ 1,00 |
| `claude-haiku-5-5`, deck | 12,7 s · R$ 0,014 | 18,8 s · R$ 0,018 | 45,0 s · R$ 0,040 |
| `claude-haiku-5-5`, densas | 13,7 s · R$ 0,044 | 37,2 s · R$ 0,060 | 46,5 s · R$ 0,066 |
| `gpt-6.2-sol`, deck | **163,1 s** · R$ 0,120 | **89,4 s** · R$ 0,183 | **134,6 s** · R$ 0,294 |
| `gpt-6.2-sol`, densas | 17,7 s · R$ 0,473 | 31,2 s · R$ 0,525 | 59,7 s · R$ 0,643 |

O primário cumpre os dois tetos nas seis faixas, com **15 vezes de folga no custo** e
**2,5 vezes no tempo**. A reserva cumpre o custo em todas e estoura o tempo no deck —
aceito, porque é um caminho que só roda quando o primário caiu, e um atraso é melhor que
uma preparação perdida.

### Qualidade

Vinte questões do primário foram lidas uma a uma, conferindo o gabarito e abrindo a
página citada: **19 corretas**. O erro não foi alucinação — a questão perguntava a
definição de qualidade "na visão do fabricante", marcou como certa a definição da visão
*transcendental*, e **nenhuma das quatro alternativas trazia a resposta correta**; a
explicação enunciava o fato certo. É questão mal construída, e é o que o sinal precoce
do piloto vai medir (RF-24, proporção de questões reportadas).

A checagem automática que acompanha toda execução — 4 alternativas, gabarito entre elas,
explicação não vazia, página citada dentro do documento — passou em 100% das execuções
bem-sucedidas dos dois escolhidos.

## Alternativas consideradas

- **`claude-sonnet-5-5`** — rejeitado por **custo e por não entregar o que foi pedido**.
  No PDF denso estoura o RNF-14 nas três faixas (R$ 0,80 / 0,88 / 1,008), porque o
  tokenizador consome 1,75× mais entrada que o da OpenAI no mesmo documento. E devolveu
  **1 questão quando foram pedidas 20**, em duas de três repetições (53 e 54 tokens de
  saída), e 19 em outra. Seria ainda assim inútil como reserva: mesma conta do primário.
- **`gemini-4-neon` e `gemini-3.8-flash`** — **não medidos no PDF denso**, e por culpa
  deste spike: as 14 falhas do Google foram todas `429` com a mensagem "your project is
  temporarily rate-limited to prevent exceeding its monthly spending cap". O teto de
  gasto do projeto foi atingido no meio da matriz, e o PDF denso rodava por último.
  **Não é um resultado sobre a confiabilidade do Google** — é um resultado sobre o
  orçamento. Ficam registrados como candidatos a terceiro provedor, a medir quando o teto
  for levantado, com ~18 execuções e ~R$ 13.
- **Nível de topo** (US$ 10/50 por milhão) — eliminado pela aritmética antes de qualquer
  chamada: R$ 3,85 no PDF denso com 20 questões, contra teto de R$ 1,00.
- **Framework multi-provedor em Go** (`langchaingo` e semelhantes) — o ADR-0021 já é
  hexagonal e a porta `ai` é a costura. Um framework seria uma segunda abstração sobre a
  primeira, e um wrapper de menor denominador comum esconde as diferenças que este spike
  precisou medir. Cada adaptador usa o SDK oficial do seu provedor; ambos têm saída
  estruturada tipada em Go.

## Consequências

- **O adaptador `ai` tem dois implementadores atrás de uma porta**, e um composto que
  tenta o primário e cai para a reserva. A pendência de `docs/architecture.md#pendências`
  está resolvida.
- **As vagas da fila `quiz_preparation` ficam em 10**, como o ADR-0008 supôs: uma
  preparação leva de 6 a 47 s no primário, então 10 vagas dão cerca de 800 preparações
  por hora, contra o pico típico de 200/h que o ADR estimou. A premissa "a confirmar" do
  ADR-0008 está confirmada.
- **O custo gravado por preparação (ADR-0015)** sai dos tokens que a própria API reporta,
  multiplicados pelo preço do provedor que atendeu — e os dois provedores têm preços
  diferentes, então o campo tem de registrar **qual** atendeu, não só quanto custou.
- **O RNF-15 (R$ 50/mês no piloto) deixa de ser restrição**: a R$ 0,066 por preparação de
  20 questões, o teto comporta mais de 700 preparações por mês.
- **`MaxTokens` precisa de 32.000 na Anthropic.** Com 16.000, duas execuções de 20
  questões no PDF denso vieram truncadas e foram contadas como falha do modelo até a
  causa aparecer; a maior resposta legítima usou 20.046 tokens de saída.
- **Fica em aberto, e é a única coisa que este spike não respondeu: quando desistir do
  primário.** O RNF-03 dá 30 s para 5 questões *no total*, então um primário que gasta
  25 s para falhar e uma reserva que leva 19 s violam o requisito mesmo entregando a
  questão. O limite de desistência precisa ser arbitrado no item 0017 e medido no piloto;
  com 20 questões (120 s) há folga, com 5 quase nenhuma.

## Alternativas consideradas

**Pendente** — preenchida com os candidatos que perderem e a propriedade que os desqualificou.

Duas já foram descartadas antes de medir, e por motivos que a medição não mudaria:

- **Nível de topo** (US$ 10/50 por milhão). Estoura o RNF-14 já nas 10 questões de um deck (R$ 0,96 contra o teto de R$ 0,50) e chega a R$ 3,85 no PDF denso com 20. Entraria só se o RNF-14 fosse revisto.
- **Framework multi-provedor em Go** (`langchaingo` e semelhantes). O projeto já tem a abstração: o ADR-0021 é hexagonal e a porta `ai` é a costura. Um framework seria uma segunda abstração sobre a primeira, e um wrapper de menor denominador comum esconde justamente o que este spike precisa comparar — o comportamento nativo de cada provedor no formato exigido. Cada adaptador usa o SDK oficial do seu provedor.

## Consequências

**Pendente.**

## Referências

- Item 0016 do backlog: `docs/backlog/0016-spike-provedor-e-modelo-de-ia.md`.
- `docs/prd.md#risco-principal` — qualidade das questões.
- RNF-03 (tempo), RNF-14 (custo por sessão), RNF-15 (teto mensal no piloto), em `docs/requirements.md`.
- ADR-0008 (filas e vagas), ADR-0015 (custo gravado por preparação), ADR-0021 (hexagonal), ADR-0023 (extração do texto).
