# 0023. `pdftotext` do Poppler para extrair o texto das páginas do PDF

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-11-17 |

## Contexto

O ADR-0009 deixou a extração de texto do PDF para um ADR próprio, com o `pdftotext` (Poppler) como candidata, a ser confirmada por um teste com PDFs reais. É a pendência de `docs/architecture.md#pendências` que bloqueia a porta `TextExtractor`, e a condicional que os ADRs 0009 e 0020 deixaram aberta: "o container do worker precisa do Poppler, se o ADR de extração confirmar o `pdftotext`".

O adaptador precisa entregar três coisas: o texto de cada página, numerado, para `pages` (RF-13); o número de páginas, para `documents.page_count` e o limite do RNF-07 (≤ 20 MB e ≤ 300 páginas); e um dos motivos de recusa do RF-14 — `scanned`, `corrupted`, `password_protected`, `too_many_pages` ou `processing_failed` — quando o PDF não serve. O RNF-05 dá p95 ≤ 10 s para processar um PDF no limite, incluindo a espera na fila.

O spike 0010 mediu o `pdftotext` sobre uma amostra de 27 PDFs: 5 da disciplina do piloto (dois decks do PowerPoint para Microsoft 365, de 54 e 46 páginas em 16:9, um PDF gerado por `pdf-lib`, um documento do Word para Microsoft 365 e um do LibreOffice Writer); 8 de outras disciplinas brasileiras de qualidade de software, escolhidos por gerador diferente (PowerPoint 2016 e 2019, LibreOffice Impress, Quartz do macOS, um handout com 6 slides por página, slides com muita imagem, texto corrido de 67 páginas e um A4 passado por conversor); e 14 construídos para exercitar cada motivo de recusa e um artigo em duas colunas. A amostra não inclui decks de Google Slides, Canva ou Keynote.

O que foi medido, na versão do Poppler da imagem (25.03, Debian trixie):

| Pergunta | Resultado |
| -------- | --------- |
| Tempo de extração | 0,45 s para 300 páginas de texto; 0,11 s para 67 páginas; 0,02 s para slides. Vinte vezes abaixo dos 10 s do RNF-05, que ainda precisa cobrir a espera na fila. |
| Acentuação | Correta em UTF-8 nos doze geradores, com travessão, aspas curvas e emoji preservados. |
| Fidelidade | O texto sai na página certa em todos os PDFs com texto, e as duas colunas de um artigo saem na ordem certa. Num handout de 6 slides por página, os blocos dos 6 slides se intercalam dentro da página — a citação continua certa, porque a unidade citada é a página. |
| Páginas só com imagem | Extraem 0 caracteres, o que as torna reconhecíveis. |
| Senha de abertura | `pdfinfo` e `pdftotext` saem com código 1 e `Command Line Error: Incorrect password`. |
| PDF truncado | Saem com código 1 e um erro de sintaxe, cuja mensagem muda entre versões do Poppler. |
| `xref` ou cabeçalho `%PDF` quebrados | O Poppler reconstrói e extrai tudo: não são distinguíveis de um PDF íntegro. |
| Senha de dono que proíbe copiar texto | O `pdftotext` extrai normalmente; a permissão não é respeitada. |

A mesma amostra passou pelo `ledongthuc/pdf`, a biblioteca em Go puro mais usada, para checar a nota do ADR-0009 de que as libs em Go extraem mal slides e colunas. No texto deu empate, inclusive nos PDFs da disciplina, e a nota não se sustentou; a diferença que decidiu está em outro lugar, e é o primeiro item de "Alternativas consideradas".

A densidade de texto por página separa os dois casos, mas a folga é menor do que os PDFs de outras disciplinas sugeriam. Em todos os decks reais há páginas quase vazias: divisórias que só têm o título (de 16 a 48 caracteres) e slides só de figura (0 caracteres). Nos decks de outras disciplinas são de 0 a 4 em 15 a 30 páginas, 87% ou mais com conteúdo; no deck de 54 páginas da disciplina do piloto são **17**, o que dá 69%. Num PDF escaneado, nenhuma página tem texto. Um limiar por página recusaria slides legítimos; a proporção de páginas com texto, não.

## Decisão

- **`pdftotext` do Poppler**, chamado pelo worker como processo separado, é o `TextExtractor`. O `poppler-utils` entra na imagem única da aplicação, o que confirma a condicional dos ADRs 0009 e 0020.
- A chamada é `pdftotext -enc UTF-8 -eol unix <arquivo> -`, uma por documento. As páginas vêm separadas por form feed (`\f`), na ordem, e cada uma vira uma linha de `pages` com o texto sem espaços nas pontas — vazio quando a página é só imagem. **Sem `-layout`**: o modo padrão lê as duas colunas de um artigo na ordem certa, e o `-layout` as intercala linha a linha, quebrando as frases no meio.
- A ordem no worker é: `pdfinfo` para o número de páginas → recusa `too_many_pages` acima de 300 → `pdftotext` → regra do escaneado. O limite de 20 MB é verificado no envio, antes de gravar, e não chega aqui.
- **Regra do escaneado:** uma página é significativa quando tem 50 caracteres ou mais, desconsiderando espaços. O documento é recusado como `scanned` quando menos da metade das suas páginas é significativa. Na amostra, o pior caso legítimo é o deck de 54 páginas da disciplina, com 69% de páginas significativas; os outros PDFs reais ficaram entre 85% e 100%; um PDF com 3 de 15 páginas escaneadas ficou em 67%; e os escaneados, em 0%. Os 50 caracteres caem na folga entre a divisória mais cheia da amostra (48) e a página de conteúdo mais vazia (75).
- **Classificação das falhas:** saída diferente de zero com `Incorrect password` no `stderr` é `password_protected`; qualquer outra saída diferente de zero é `corrupted`. Só a mensagem da senha é comparada, porque é a única estável entre as versões do Poppler que foram testadas.
- O `pdftotext` roda com um limite de 30 s. Estourá-lo, não encontrar o binário ou falhar ao gravar as páginas é `processing_failed`.
- Senha de dono não é motivo de recusa: o PDF abre, o texto sai, e o aluno enviou o próprio material.

## Alternativas consideradas

- **`ledongthuc/pdf`, biblioteca em Go puro.** Medida na mesma amostra, empata no texto: a mediana de caracteres por página é igual nos 13 PDFs reais, 300 páginas levam 0,51 s, a acentuação sai certa, as duas colunas saem na ordem certa e o handout de 6 slides por página sai melhor que no `pdftotext`, agrupado por slide. Dispensaria o processo externo e o Poppler na imagem. Foi recusada porque **não suporta criptografia AES-256**: entra em panic com `malformed PDF: 256-bit encryption key` em qualquer PDF cifrado assim, inclusive nos que abrem sem senha porque só têm senha de dono — material legítimo seria recusado, e hoje o AES-256 é o padrão das ferramentas que "protegem" um PDF. Com RC4 de 128 bits funciona. Também descarta os emoji que o `pdftotext` preserva. Pelo mesmo erro nos dois casos, também não distingue `password_protected` de `corrupted` (RF-14), e qualquer chamada precisa de `recover`. A nota do ADR-0009 sobre a qualidade da extração não se confirmou; o motivo da recusa é a criptografia e a classificação das falhas.
- **`rsc.io/pdf` e `pdfcpu`.** O `ledongthuc/pdf` é o fork do `rsc.io/pdf` que já traz a extração de texto pronta, e o `pdfcpu` extrai conteúdo bruto, imagens e páginas, não o texto por página.
- **MuPDF (`mutool`).** Extração melhor que a do Poppler, mas licença AGPL.
- **`pdfcpu` só para validar e contar páginas.** Uma dependência a mais para responder o que o `pdfinfo` já responde, com o Poppler na imagem de qualquer forma.
- **Chamar o Poppler por cgo (`go-poppler`).** Obrigaria `CGO_ENABLED=1` e as bibliotecas C na imagem de build, e um `pdftotext` travado derrubaria o worker em vez de só o processo filho.
- **OCR dos escaneados (`tesseract`, `ocrmypdf`).** O RF-14 recusa o PDF escaneado em vez de lê-lo, e o OCR levaria minutos num PDF no limite, contra os 10 s do RNF-05. Fica fora do MVP.
- **`pdftotext -layout`.** Agrupa melhor os handouts com vários slides por página, mas intercala linha a linha as duas colunas de um artigo. Quebrar frases no meio é pior para gerar questão do que intercalar blocos inteiros de slide, que é o que o modo padrão faz.

## Consequências

- O Dockerfile instala `poppler-utils` na imagem final, usada pela `api` e pelo `worker` (ADR-0020), que vai de 55 para 69 MB. O `pdftotext` passa a ser uma dependência de runtime do worker: o `/readyz` não o cobre, mas o teste de integração do processamento, sim.
- O worker depende de mensagens de erro de um processo externo. A versão do Poppler vem fixada pela imagem base; mudar a imagem base pode mudar as mensagens, e o teste de integração do item 0011 cobre os PDFs protegido, truncado e escaneado para pegar isso.
- Com 0,45 s no pior caso, os 10 s do RNF-05 ficam quase todos para a espera na fila, o que o teste de carga do item 0024 vai medir.
- Um PDF de uma página só com um título é recusado como `scanned`. É o comportamento desejado: não há texto para gerar questão.
- Um PDF escaneado com camada de OCR passa como PDF normal, porque tem texto. Também é o comportamento desejado.
- Um PDF com `xref` ou cabeçalho quebrado que o Poppler conserta é processado em vez de recusado como `corrupted`. Aceitável: o texto sai correto. O `ledongthuc/pdf` recusa os dois, e nisso é mais estrito.
- A regra do escaneado tem 19 pontos de folga no pior caso da amostra, não os 37 que os PDFs de outras disciplinas indicavam: um deck em que mais da metade das páginas é divisória ou figura seria recusado como `scanned`. É o número a revisitar se um PDF legítimo for recusado no piloto, e o ajuste é um ADR novo, não uma edição deste.

## Referências

ADR-0009, ADR-0020, ADR-0021; RF-13, RF-14; RNF-05, RNF-07; item 0010 do backlog.
