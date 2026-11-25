# 0024. Provedor e modelo de IA para gerar as questões

| Campo  | Valor                         |
| ------ | ----------------------------- |
| Status | Proposto — método fixado, medição pendente |
| Data   | 2026-11-25                    |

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

| Nível | Modelo | Por que está na lista |
| ----- | ------ | --------------------- |
| Médio | `claude-sonnet-5-5` | US$ 2/10 por milhão; folga de 23% no pior caso |
| Médio | GPT-6.1 Sol | mesma faixa de preço |
| Médio | Gemini 3.1 Pro | mesma faixa; preço promocional até 31/12/2026, o que o ADR tem de registrar |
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

### Quando para

O spike termina quando, para os quatro candidatos, existirem: custo e tempo das 24 execuções, as três marcas das 80 questões lidas, e a comparação contra os tetos do RNF-03 e do RNF-14. **Nenhum ajuste de prompt depois de começar a medir** — melhorar o prompt de um candidato e não dos outros é o que transforma comparação em preferência. Se o prompt se mostrar ruim para todos, a medição recomeça do zero com o prompt novo, e o ADR registra as duas rodadas.

### Onde o harness mora

`tmp/`, descartável e fora do git, como o spike 0010 fez. Nada do harness entra no produto: o adaptador `ai` é do item 0017.

## Decisão

**Pendente.** Preenchida quando a medição terminar.

O que cada resposta muda, como o item 0016 estabelece: o ADR fixa o adaptador `ai`, as vagas da fila `quiz_preparation` (ADR-0008) e o cálculo do custo gravado por preparação (ADR-0015).

**Se nenhum candidato cumprir custo e tempo juntos**, o conflito volta ao autor antes do item 0017, e as saídas são três: rever o RNF-03, rever o RNF-14, ou reduzir a quantidade de questões por chamada — dividindo uma sessão de 20 em chamadas menores, o que muda o custo e o tempo em direções opostas.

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
