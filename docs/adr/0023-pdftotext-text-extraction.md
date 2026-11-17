# 0023. `pdftotext` do Poppler para extrair o texto das páginas do PDF

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-11-17 |

## Contexto

O ADR-0009 deixou a extração de texto do PDF para um ADR próprio, com o `pdftotext` (Poppler) como candidata, a ser confirmada por um teste com PDFs reais. É a pendência de `docs/architecture.md#pendências` que bloqueia a porta `TextExtractor`, e a condicional que os ADRs 0009 e 0020 deixaram aberta: "o container do worker precisa do Poppler, se o ADR de extração confirmar o `pdftotext`".

O adaptador precisa entregar três coisas: o texto de cada página, numerado, para `pages` (RF-13); o número de páginas, para `documents.page_count` e o limite do RNF-07 (≤ 20 MB e ≤ 300 páginas); e um dos motivos de recusa do RF-14 — `scanned`, `corrupted`, `password_protected`, `too_many_pages` ou `processing_failed` — quando o PDF não serve. O RNF-05 dá p95 ≤ 10 s para processar um PDF no limite, incluindo a espera na fila.

O spike 0010 mediu o `pdftotext` sobre uma amostra de 20 PDFs: 8 reais de disciplinas brasileiras de qualidade de software, escolhidos por gerador diferente (PowerPoint 2016 e 2019, LibreOffice Impress, Quartz do macOS, um handout com 6 slides por página, slides com muita imagem, texto corrido de 67 páginas e um A4 passado por conversor), e 12 construídos para exercitar cada motivo de recusa. **A amostra não inclui PDFs da disciplina do piloto**, nem decks de Google Slides, Canva ou Keynote.

O que foi medido, na versão do Poppler da imagem (25.03, Debian trixie):

| Pergunta | Resultado |
| -------- | --------- |
| Tempo de extração | 0,45 s para 300 páginas de texto; 0,11 s para 67 páginas; 0,02 s para slides. Vinte vezes abaixo dos 10 s do RNF-05, que ainda precisa cobrir a espera na fila. |
| Acentuação | Correta em UTF-8 nos oito geradores. |
| Fidelidade | O texto sai na página certa em todos os PDFs com texto. Num handout de 6 slides por página, o texto dos 6 se mistura dentro da página — a citação continua certa, porque a unidade citada é a página. |
| Páginas só com imagem | Extraem 0 caracteres, o que as torna reconhecíveis. |
| Senha de abertura | `pdfinfo` e `pdftotext` saem com código 1 e `Command Line Error: Incorrect password`. |
| PDF truncado | Saem com código 1 e um erro de sintaxe, cuja mensagem muda entre versões do Poppler. |
| `xref` ou cabeçalho `%PDF` quebrados | O Poppler reconstrói e extrai tudo: não são distinguíveis de um PDF íntegro. |
| Senha de dono que proíbe copiar texto | O `pdftotext` extrai normalmente; a permissão não é respeitada. |

A densidade de texto por página separa bem os dois casos. Nos slides reais, de 0 a 4 páginas de 15 a 30 ficam quase vazias (divisórias e slides só de figura, de 0 a 26 caracteres), e nunca menos de 87% das páginas têm conteúdo. Num PDF escaneado, nenhuma página tem. Um limiar por página recusaria slides legítimos; a proporção de páginas com texto, não.

## Decisão

- **`pdftotext` do Poppler**, chamado pelo worker como processo separado, é o `TextExtractor`. O `poppler-utils` entra na imagem única da aplicação, o que confirma a condicional dos ADRs 0009 e 0020.
- A chamada é `pdftotext -layout -enc UTF-8 -eol unix <arquivo> -`, uma por documento. As páginas vêm separadas por form feed (`\f`), na ordem, e cada uma vira uma linha de `pages` com o texto sem espaços nas pontas — vazio quando a página é só imagem. O `-layout` é parte da decisão: sem ele, o texto dos 6 slides de um handout se intercala linha a linha; com ele, cada slide fica junto e a hierarquia dos marcadores se mantém.
- A ordem no worker é: `pdfinfo` para o número de páginas → recusa `too_many_pages` acima de 300 → `pdftotext` → regra do escaneado. O limite de 20 MB é verificado no envio, antes de gravar, e não chega aqui.
- **Regra do escaneado:** uma página é significativa quando tem 50 caracteres ou mais, desconsiderando espaços. O documento é recusado como `scanned` quando menos da metade das suas páginas é significativa. Na amostra, os PDFs legítimos ficaram em 87% ou mais de páginas significativas, um PDF com 3 de 15 páginas escaneadas ficou em 67%, e os escaneados em 0%.
- **Classificação das falhas:** saída diferente de zero com `Incorrect password` no `stderr` é `password_protected`; qualquer outra saída diferente de zero é `corrupted`. Só a mensagem da senha é comparada, porque é a única estável entre as versões do Poppler que foram testadas.
- O `pdftotext` roda com um limite de 30 s. Estourá-lo, não encontrar o binário ou falhar ao gravar as páginas é `processing_failed`.
- Senha de dono não é motivo de recusa: o PDF abre, o texto sai, e o aluno enviou o próprio material.

## Alternativas consideradas

- **Bibliotecas em Go puro** (`ledongthuc/pdf`, `rsc.io/pdf`, `pdfcpu`). Extraem mal slides e colunas, que é o formato da maior parte do material da disciplina (ADR-0009).
- **MuPDF (`mutool`).** Extração melhor que a do Poppler, mas licença AGPL.
- **`pdfcpu` só para validar e contar páginas.** Uma dependência a mais para responder o que o `pdfinfo` já responde, com o Poppler na imagem de qualquer forma.
- **Chamar o Poppler por cgo (`go-poppler`).** Obrigaria `CGO_ENABLED=1` e as bibliotecas C na imagem de build, e um `pdftotext` travado derrubaria o worker em vez de só o processo filho.
- **OCR dos escaneados (`tesseract`, `ocrmypdf`).** O RF-14 recusa o PDF escaneado em vez de lê-lo, e o OCR levaria minutos num PDF no limite, contra os 10 s do RNF-05. Fica fora do MVP.
- **`pdftotext` sem `-layout`.** Mais previsível em texto corrido, mas embaralha os handouts com vários slides por página.

## Consequências

- O Dockerfile instala `poppler-utils` na imagem final, usada pela `api` e pelo `worker` (ADR-0020), que vai de 55 para 69 MB. O `pdftotext` passa a ser uma dependência de runtime do worker: o `/readyz` não o cobre, mas o teste de integração do processamento, sim.
- O worker depende de mensagens de erro de um processo externo. A versão do Poppler vem fixada pela imagem base; mudar a imagem base pode mudar as mensagens, e o teste de integração do item 0011 cobre os PDFs protegido, truncado e escaneado para pegar isso.
- Com 0,45 s no pior caso, os 10 s do RNF-05 ficam quase todos para a espera na fila, o que o teste de carga do item 0024 vai medir.
- Um PDF de uma página só com um título é recusado como `scanned`. É o comportamento desejado: não há texto para gerar questão.
- Um PDF escaneado com camada de OCR passa como PDF normal, porque tem texto. Também é o comportamento desejado.
- Um PDF com `xref` ou cabeçalho quebrado que o Poppler conserta é processado em vez de recusado como `corrupted`. Aceitável: o texto sai correto.
- A regra do escaneado e o limiar de 50 caracteres valem para a amostra do spike, não para PDFs da disciplina do piloto. Se um PDF real cair do lado errado da regra, o ajuste é um ADR novo, não uma edição deste.

## Referências

ADR-0009, ADR-0020, ADR-0021; RF-13, RF-14; RNF-05, RNF-07; item 0010 do backlog.
