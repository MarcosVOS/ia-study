# Wireframes e fluxo de telas

As telas do MVP em baixa fidelidade: caixas e setas, sem cor nem estilo. Para cada tela, o que ela mostra, as ações que levam a outra tela e os estados. Para cada story do MVP, as telas que ela percorre.

Fontes: `docs/user-stories.md` e `docs/glossary.md`. As regras ficam nos critérios de aceite das stories; aqui só aparece onde cada regra se mostra na tela. As convenções das stories (sem login, dados de outro aluno, confirmação de ações destrutivas, busca, ordem das listas) valem para todas as telas e não são repetidas.

Os desenhos estão em texto, versionados junto do código. Um desenho no Excalidraw ou no Figma, se existir, entra como link na tela correspondente e não substitui o texto.

## Telas e modais

| Id | Tela | Stories |
| -- | ---- | ------- |
| T-01 | Criar conta | US-01 |
| T-02 | Login | US-02, US-03 |
| T-03 | Esqueci a senha | US-04 |
| T-04 | Nova senha | US-04 |
| T-05 | Disciplinas | US-02, US-06, US-07 |
| T-06 | Disciplina | US-08 a US-13, US-16, US-17, US-20 |
| T-07 | Nova sessão | US-13 |
| T-08 | Preparando a sessão | US-13 |
| T-09 | Questão | US-14, US-15, US-17, US-18 |
| T-10 | Resultado | US-14, US-20 |
| T-11 | Histórico | US-19 |
| T-12 | Detalhe da sessão | US-19 |
| T-13 | Conta | US-03, US-05 |

| Id | Modal | Aberto em | Stories |
| -- | ----- | --------- | ------- |
| M-01 | Nome da disciplina (criar e renomear) | T-05, T-06 | US-06, US-08 |
| M-02 | Apagar disciplina | T-06 | US-09 |
| M-03 | Apagar PDF | T-06 | US-12 |
| M-04 | Sessão em andamento | T-06 | US-13, US-20 |
| M-05 | Encerrar sessão | T-06, T-09 | US-17 |
| M-06 | Reportar questão | T-09 | US-18 |
| M-07 | Refazer as que errei | T-06, T-08, T-10 | US-20 |
| M-08 | Excluir conta | T-13 | US-05 |

Toda tela depois do login tem o mesmo cabeçalho: o nome do produto, que leva a T-05, e um menu com "Conta" (T-13) e "Sair" (logout, US-03).

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
```

## Fluxo de navegação

```mermaid
flowchart TD
    T01[T-01 Criar conta] -->|conta criada| T05
    T01 -->|e-mail já em uso: recuperar senha| T03
    T02[T-02 Login] -->|login| T05
    T02 -->|criar conta| T01
    T02 -->|esqueci a senha| T03
    T03[T-03 Esqueci a senha] -->|link no e-mail| T04[T-04 Nova senha]
    T04 -->|senha nova| T05
    T04 -->|link inválido: pedir outro| T03

    T05[T-05 Disciplinas] -->|abrir disciplina| T06
    T05 -.->|criar| M01([M-01 Nome da disciplina])
    T06[T-06 Disciplina] -.->|renomear| M01
    T06 -.->|apagar disciplina| M02([M-02 Apagar disciplina])
    M02 -->|confirmado| T05
    T06 -.->|apagar PDF| M03([M-03 Apagar PDF])

    T06 -->|nova sessão| T07[T-07 Nova sessão]
    T06 -.->|nova sessão ou refazer, com sessão em andamento| M04([M-04 Sessão em andamento])
    M04 -->|retomar| T09
    M04 -.->|encerrar| M05([M-05 Encerrar sessão])
    T06 -->|retomar| T09
    T06 -->|sessão sendo preparada: acompanhar| T08
    T06 -.->|refazer as que errei| M07([M-07 Refazer as que errei])
    M07 -->|confirmado| T09

    T07 -->|confirmar| T08[T-08 Preparando a sessão]
    T08 -->|pronta| T09[T-09 Questão]
    T08 -->|nenhuma inédita: escolher outros PDFs| T07
    T08 -->|nenhuma inédita: enviar mais material| T06
    T08 -.->|nenhuma inédita: refazer as que errei| M07

    T09 -->|próxima| T09
    T09 -->|última respondida ou reportada| T10[T-10 Resultado]
    T09 -.->|questão com problema| M06([M-06 Reportar questão])
    T09 -.->|encerrar| M05
    M05 -->|confirmado| T06
    T10 -.->|refazer as que errei| M07
    T10 -->|voltar à disciplina| T06

    T06 -->|histórico| T11[T-11 Histórico]
    T11 -->|abrir sessão| T12[T-12 Detalhe da sessão]
    T11 -->|em andamento: retomar| T09

    T13[T-13 Conta] -.->|excluir conta| M08([M-08 Excluir conta])
    M08 -->|confirmado| T02
    T13 -->|sair| T02
```

Seta contínua: muda de tela. Seta tracejada: abre um modal sobre a tela atual.

## Estados

Os quatro estados de cada tela:

- **Carregando**: a tela busca os dados ou espera a resposta de uma ação. O botão da ação fica desabilitado até a resposta, para não enviar duas vezes.
- **Vazio**: a tela não tem dados para mostrar.
- **Erro**: a ação foi recusada (o motivo aparece no campo ou na tela) ou falhou (aparece "não foi possível…" e um botão para tentar de novo).
- **Sucesso**: a tela com os dados, ou o resultado da ação.

As listas de T-05, T-06 e T-11 carregam por páginas (ADR-0014): ao chegar ao fim da lista, a próxima página aparece embaixo, com linhas de espera enquanto carrega. Os estados "processando", "preparando a sessão" e seus resultados se atualizam sozinhos, sem recarregar a tela.

"—" quer dizer que o estado não se aplica à tela. "Não encontrado" (convenção das stories) vale para T-06 a T-12 e não é repetido nelas.

## Contas

### T-01 Criar conta

```
+--------------------------------------+
| Criar conta                          |
|                                      |
| E-mail  [__________________________] |
| Senha   [__________________________] |
|         pelo menos 8 caracteres      |
|                                      |
| [Criar conta]                        |
|                                      |
| Já tem conta? Entrar                 |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto a conta é criada. |
| Vazio | — |
| Erro | E-mail inválido ou senha curta: erro no campo. E-mail já em uso: mensagem com o atalho "Recuperar senha" (T-03). |
| Sucesso | Vai para T-05, já logado. |

### T-02 Login

```
+--------------------------------------+
| Entrar                               |
|                                      |
| E-mail  [__________________________] |
| Senha   [__________________________] |
|                                      |
| [Entrar]                             |
|                                      |
| Esqueci a senha                      |
| Não tem conta? Criar conta           |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto confere e-mail e senha. |
| Vazio | — |
| Erro | "E-mail ou senha inválidos", sem dizer qual dos dois. Limite de tentativas atingido: "muitas tentativas, tente de novo em 15 minutos". |
| Sucesso | Vai para T-05, ou para a tela que o aluno tentou abrir antes do login. |

T-02 é também o destino do logout (US-03), da exclusão de conta (US-05) e de qualquer tela aberta sem login.

### T-03 Esqueci a senha

```
+--------------------------------------+
| Recuperar senha                      |
|                                      |
| E-mail  [__________________________] |
|                                      |
| [Enviar link]                        |
|                                      |
| Voltar ao login                      |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto o pedido é enviado. |
| Vazio | — |
| Erro | E-mail em formato inválido: erro no campo. |
| Sucesso | "Se o e-mail estiver cadastrado, enviamos um link", exista a conta ou não. |

### T-04 Nova senha

Aberta pelo link do e-mail.

```
+--------------------------------------+
| Nova senha                           |
|                                      |
| Senha   [__________________________] |
|         pelo menos 8 caracteres      |
|                                      |
| [Salvar senha]                       |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Confere o link ao abrir; depois, botão desabilitado enquanto salva. |
| Vazio | — |
| Erro | Link expirado ou já usado: no lugar do formulário, "este link não vale mais" e o atalho "Pedir outro link" (T-03). Senha curta: erro no campo. |
| Sucesso | As outras sessões de login terminam; vai para T-05 com a senha nova. |

### T-13 Conta

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| Conta                                                        |
|                                                              |
| E-mail: aluno@exemplo.com                                    |
|                                                              |
| [Sair]                                                       |
|                                                              |
| Excluir conta                                                |
| Apaga todos os seus dados. Não pode ser desfeito.            |
| [Excluir conta]                                              |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Busca o e-mail. |
| Vazio | — |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | O e-mail e as ações. |

### M-08 Excluir conta

```
+--------------------------------------+
| Excluir conta                        |
|                                      |
| Vão ser apagados: disciplinas, PDFs, |
| questões, sessões, respostas e       |
| reportes.                            |
|                                      |
| Senha   [__________________________] |
|                                      |
| [Cancelar]          [Excluir conta]  |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto a conta é excluída. |
| Vazio | — |
| Erro | Senha errada: erro no campo, nada é apagado. |
| Sucesso | Vai para T-02. |

## Disciplinas

### T-05 Disciplinas

É a primeira tela depois do login.

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| Disciplinas                              [+ Nova disciplina] |
| [Buscar_____________________________]                        |
|                                                              |
| Banco de Dados                 3 PDFs                      > |
| Gestão e Qualidade de Software 5 PDFs  sessão em andamento > |
| Redes de Computadores          0 PDFs                      > |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Lista com linhas de espera. |
| Vazio | Sem disciplinas: "Crie sua primeira disciplina" e o botão "+ Nova disciplina". Busca sem resultado: "Nada encontrado para 'termo'". |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | As disciplinas, cada uma com o número de PDFs prontos e a marca "sessão em andamento" quando houver. Abrir uma leva a T-06. |

### M-01 Nome da disciplina

O mesmo modal cria (T-05) e renomeia (T-06). Ao renomear, o campo vem com o nome atual.

```
+--------------------------------------+
| Nova disciplina / Renomear           |
|                                      |
| Nome  [____________________________] |
|                                      |
| [Cancelar]                  [Salvar] |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto salva. |
| Vazio | — |
| Erro | Nome vazio, só com espaços ou com mais de 100 caracteres: erro no campo. Nome já existe: "já existe uma disciplina com esse nome". |
| Sucesso | Fecha o modal; a disciplina aparece na lista (criar) ou com o nome novo (renomear). |

### T-06 Disciplina

O centro do estudo de uma disciplina: a sessão em andamento, as ações de praticar e os PDFs.

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Disciplinas                                                |
| Gestão e Qualidade de Software        [Renomear] [Apagar]    |
|                                                              |
| +----------------------------------------------------------+ |
| | Sessão em andamento: faltam 6 de 10 questões             | |
| | [Retomar]                                     [Encerrar] | |
| +----------------------------------------------------------+ |
|                                                              |
| [Nova sessão]   [Refazer as que errei (12)]   Histórico >    |
|                                                              |
| PDFs                                          [Enviar PDF]   |
| [Buscar_____________________________]                        |
| aula-01-introducao.pdf          24 páginas      [Apagar]     |
| aula-02-qualidade.pdf           31 páginas      [Apagar]     |
| aula-03-metricas.pdf            processando...               |
| aula-04-testes.pdf     recusado: PDF escaneado    [Fechar]   |
| enviando aula-05-riscos.pdf     ███████░░░ 70%               |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Linhas de espera no bloco da sessão e na lista de PDFs. Um PDF sendo enviado aparece na lista com o progresso; depois do envio, fica "processando" até ficar pronto ou ser recusado. "Enviar PDF" continua disponível. Sessão sendo preparada: o bloco da sessão mostra "preparando a sessão" com o atalho para T-08, e "Nova sessão" e "Refazer as que errei" abrem M-04. |
| Vazio | Sem PDFs: "Envie o primeiro PDF" e o botão "Enviar PDF"; "Nova sessão" leva a T-07, que avisa que precisa de um PDF. Sem sessão em andamento nem sendo preparada: o bloco da sessão não aparece. Sem questões a refazer: "Refazer as que errei" desabilitado, com "nenhuma questão a refazer". Busca sem resultado: "Nada encontrado para 'termo'". |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". Preparação terminada sem sessão depois que o aluno saiu de T-08: o bloco da sessão mostra o resultado com as mesmas saídas de T-08 ("Tentar de novo" na falha; as três saídas no material esgotado) e um botão "Fechar" que some com o aviso. PDF recusado no envio (não é PDF, acima do limite de tamanho, nome repetido): a linha do envio some e uma mensagem diz o motivo. PDF recusado no processamento (escaneado, corrompido, protegido por senha, acima do limite de páginas, não pôde ser processado): a linha fica com "recusado" e o motivo, e "Fechar" a tira da lista. Envio interrompido: a linha some, "o envio falhou, tente de novo". |
| Sucesso | A sessão em andamento (com quantas questões faltam), as ações e os PDFs com nome e número de páginas. Um PDF pronto mostra o número de páginas e já está disponível para uma sessão. |

Ações:

- "Retomar" leva a T-09, na primeira questão sem resposta.
- "Encerrar" abre M-05.
- "Nova sessão" leva a T-07; com uma sessão em andamento, abre M-04.
- "Refazer as que errei" abre M-07; com uma sessão em andamento, abre M-04.
- "Histórico" leva a T-11.
- "Renomear" abre M-01; "Apagar" (da disciplina) abre M-02; "Apagar" (de um PDF) abre M-03.
- "Enviar PDF" abre o seletor de arquivos do navegador, para um PDF por vez.

### M-02 Apagar disciplina

```
+--------------------------------------+
| Apagar "Gestão e Qualidade de        |
| Software"?                           |
|                                      |
| Vão sumir 5 PDFs e 8 sessões, com    |
| as questões, respostas e reportes.   |
|                                      |
| [Cancelar]                  [Apagar] |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Busca as contagens ao abrir; depois, botão desabilitado enquanto apaga. |
| Vazio | — |
| Erro | Falha ao apagar: "não foi possível apagar" e "Tentar de novo". |
| Sucesso | Vai para T-05, sem a disciplina. |

### M-03 Apagar PDF

```
+--------------------------------------+
| Apagar "aula-02-qualidade.pdf"?      |
|                                      |
| Somem as questões geradas dele e as  |
| respostas a elas, que saem do        |
| histórico.                           |
|                                      |
| [Cancelar]                  [Apagar] |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto apaga. |
| Vazio | — |
| Erro | Falha ao apagar: "não foi possível apagar" e "Tentar de novo". |
| Sucesso | Fecha o modal; T-06 sem o PDF. O bloco da sessão em andamento se atualiza: menos questões faltando, ou some, se a sessão passou a concluída ou foi apagada. |

## Sessão de questões

### M-04 Sessão em andamento

Aparece em "Nova sessão" e em "Refazer as que errei" quando a disciplina já tem uma sessão em andamento, de qualquer tipo, ou uma sessão sendo preparada. Durante a preparação, o modal diz "a sessão está sendo preparada" e só oferece "Cancelar" e "Acompanhar" (T-08).

```
+--------------------------------------+
| Já existe uma sessão em andamento    |
|                                      |
| Faltam 6 de 10 questões. Retome ou   |
| encerre antes de criar outra.        |
|                                      |
| [Cancelar]   [Encerrar]   [Retomar]  |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | — |
| Vazio | — |
| Erro | — |
| Sucesso | "Retomar" leva a T-09; "Encerrar" abre M-05. Depois de encerrar, o aluno volta a T-06 e pode criar a sessão. |

### T-07 Nova sessão

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
| Nova sessão                                                  |
|                                                              |
| PDFs                                                         |
| [x] aula-01-introducao.pdf                                   |
| [x] aula-02-qualidade.pdf                                    |
| [x] aula-03-metricas.pdf                                     |
|                                                              |
| Quantidade   ( ) 5   (•) 10   ( ) 20                         |
|                                                              |
| [Cancelar]                                    [Criar sessão] |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Lista de PDFs com linhas de espera. |
| Vazio | Disciplina sem PDF pronto: "Envie um PDF antes de criar uma sessão" e o atalho para T-06; se houver PDF processando, "espere o processamento terminar". |
| Erro | Nenhum PDF marcado: "Criar sessão" desabilitado. Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | Todos os PDFs prontos marcados e quantidade 10; PDFs processando ou recusados não aparecem. "Criar sessão" leva a T-08. |

### T-08 Preparando a sessão

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
|                                                              |
|                 Preparando a sessão...                       |
|        Você pode sair desta tela; a sessão aparece           |
|        em andamento na disciplina quando ficar pronta.       |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | "Preparando a sessão" enquanto as questões são geradas. Sair da tela não interrompe a preparação; o resultado aparece depois em T-06. |
| Vazio | Nenhuma questão inédita (material esgotado): a sessão não é criada, e aparecem três saídas: "Refazer as que errei" (M-07), "Escolher outros PDFs" (T-07) e "Enviar mais material" (T-06). |
| Erro | Falha na geração: a sessão não é criada, "não foi possível preparar a sessão" e "Tentar de novo". |
| Sucesso | Vai para T-09, na primeira questão. Com menos questões inéditas que as pedidas, T-09 abre com o aviso "a sessão tem 4 questões: o material não rendeu mais questões inéditas". |

### T-09 Questão

A mesma tela antes e depois da resposta.

```
Antes de responder
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                  [Encerrar] |
| Questão 3 de 10                                              |
|                                                              |
| Qual característica da ISO/IEC 25010 trata da facilidade     |
| de modificar o software?                                     |
|                                                              |
| ( ) A. Usabilidade                                           |
| ( ) B. Manutenibilidade                                      |
| ( ) C. Portabilidade                                         |
| ( ) D. Confiabilidade                                        |
|                                                              |
| Questão com problema                          [Confirmar]    |
+--------------------------------------------------------------+

Depois de um erro
+--------------------------------------------------------------+
| Questão 3 de 10                                              |
|                                                              |
| (x) A. Usabilidade                      sua resposta: erro   |
| ( ) B. Manutenibilidade                 gabarito             |
| ( ) C. Portabilidade                                         |
| ( ) D. Confiabilidade                                        |
|                                                              |
| Explicação                                                   |
| A manutenibilidade reúne modificabilidade, testabilidade...  |
| Citação: aula-02-qualidade.pdf, página 14          |
|                                                              |
| Questão com problema                          [Próxima]      |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Busca a questão; depois de "Confirmar", botão desabilitado enquanto a resposta é gravada. |
| Vazio | — |
| Erro | Nenhuma alternativa escolhida: "Confirmar" desabilitado. Falha ao gravar a resposta: "não foi possível gravar a resposta" e "Tentar de novo", com a alternativa escolhida mantida. |
| Sucesso | Acerto: "você acertou" e "Próxima". Erro: a resposta marcada como erro, o gabarito, a explicação com a citação (PDF e página) e "Próxima". A resposta não pode mais ser trocada. Na última questão, "Próxima" vira "Ver resultado" e leva a T-10. |

Ações:

- "Questão com problema" abre M-06, antes ou depois de responder.
- "Encerrar" abre M-05.
- Sair da tela sem encerrar deixa a sessão em andamento (US-16).

### M-06 Reportar questão

```
+--------------------------------------+
| Questão com problema                 |
|                                      |
| ( ) Gabarito errado                  |
| ( ) Fora do material                 |
| ( ) Confusa                          |
|                                      |
| A questão não volta a aparecer. O    |
| reporte não pode ser desfeito.       |
|                                      |
| [Cancelar]                [Reportar] |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto o reporte é gravado. |
| Vazio | — |
| Erro | Nenhum motivo escolhido: "Reportar" desabilitado. Falha ao gravar: "não foi possível reportar" e "Tentar de novo". |
| Sucesso | T-09 segue para a próxima questão; se era a última sem resposta, vai para T-10. |

### M-05 Encerrar sessão

```
+--------------------------------------+
| Encerrar a sessão?                   |
|                                      |
| Você respondeu 4 de 10. As respostas |
| ficam no histórico; as 6 questões    |
| sem resposta voltam a ser inéditas.  |
|                                      |
| [Cancelar]                [Encerrar] |
+--------------------------------------+
```

Sem nenhuma resposta, o texto diz que a sessão vai ser apagada.

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto encerra. |
| Vazio | — |
| Erro | Falha ao encerrar: "não foi possível encerrar" e "Tentar de novo". |
| Sucesso | Vai para T-06, sem o bloco da sessão em andamento. |

### T-10 Resultado

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
| Sessão concluída                                             |
|                                                              |
| 7 acertos de 9 questões respondidas                          |
|                                                              |
| [Refazer as que errei]                [Voltar à disciplina]  |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Busca o resultado. |
| Vazio | — |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | Acertos sobre questões respondidas (questões reportadas não contam). "Refazer as que errei" (M-07) só aparece se houve erro. |

## Histórico e refazer

### M-07 Refazer as que errei

```
+--------------------------------------+
| Refazer as que errei                 |
|                                      |
| Você tem 12 questões a refazer.      |
|                                      |
| Quantidade   ( ) 5   (•) 10   ( ) 20 |
|                                      |
| [Cancelar]                 [Começar] |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto a sessão é criada. Não há preparação. |
| Vazio | — (sem questões a refazer, o modal não abre: o botão de T-06 fica desabilitado). |
| Erro | Falha ao criar: "não foi possível criar a sessão" e "Tentar de novo". |
| Sucesso | Vai para T-09, na primeira questão. Com menos questões a refazer que as pedidas, a sessão vem com as que existem. |

### T-11 Histórico

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
| Histórico                                                    |
|                                                              |
| 24/10/2026  nova     em andamento   3 de 4               >   |
| 23/10/2026  refazer  concluída      5 de 6               >   |
| 22/10/2026  nova     concluída      7 de 9               >   |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Lista com linhas de espera. |
| Vazio | Sem sessões: "Crie sua primeira sessão" e o atalho "Nova sessão" (T-07). |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | As sessões, da mais recente para a mais antiga, com data, tipo, estado e acertos sobre questões respondidas. Abrir uma leva a T-12; a sessão em andamento também tem "Retomar" (T-09). |

### T-12 Detalhe da sessão

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Histórico                                                  |
| Sessão de 22/10/2026 · nova · 7 de 9                         |
|                                                              |
| 1. Qual característica da ISO/IEC 25010...           erro    |
|    Sua resposta: A. Usabilidade                              |
|    Gabarito: B. Manutenibilidade                             |
|    Explicação: A manutenibilidade reúne...                   |
|    Citação: aula-02-qualidade.pdf, página 14       |
|                                                              |
| 2. O que mede a complexidade ciclomática?            acerto  |
|    ...                                                       |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Lista com linhas de espera. |
| Vazio | — (uma sessão sem respostas é apagada ao encerrar e não chega ao histórico; uma em andamento sem respostas mostra só "nenhuma questão respondida ainda"). |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | Cada questão respondida com a resposta do aluno, o gabarito, a explicação e a citação. Questões reportadas e as respostas a elas não aparecem. |

## Telas por story

O caminho de cada story do MVP pelas telas. As setas são as ações; os estados não felizes estão nas tabelas de cada tela.

| Story | Telas | Caminho |
| ----- | ----- | ------- |
| US-01 Criar conta | T-02, T-01, T-05 | T-02 → "Criar conta" → T-01 → "Criar conta" → T-05. E-mail em uso → "Recuperar senha" → T-03. |
| US-02 Fazer login | T-02, T-05 | T-02 → "Entrar" → T-05 (ou a tela que o aluno tentou abrir). |
| US-03 Fazer logout | qualquer tela, T-13, T-02 | Cabeçalho ou T-13 → "Sair" → T-02. |
| US-04 Recuperar senha | T-02, T-03, T-04, T-05 | T-02 → "Esqueci a senha" → T-03 → "Enviar link" → link no e-mail → T-04 → "Salvar senha" → T-05. Link inválido → "Pedir outro link" → T-03. |
| US-05 Excluir conta | T-13, M-08, T-02 | Cabeçalho → "Conta" → T-13 → "Excluir conta" → M-08 → "Excluir conta" → T-02. |
| US-06 Criar disciplina | T-05, M-01 | T-05 → "+ Nova disciplina" → M-01 → "Salvar" → T-05. |
| US-07 Listar e buscar disciplinas | T-05 | T-05 → digitar no campo de busca. |
| US-08 Renomear disciplina | T-06, M-01 | T-06 → "Renomear" → M-01 → "Salvar" → T-06. |
| US-09 Apagar disciplina | T-06, M-02, T-05 | T-06 → "Apagar" → M-02 → "Apagar" → T-05. |
| US-10 Enviar PDF | T-06 | T-06 → "Enviar PDF" → seletor de arquivos → progresso na lista → "processando" → PDF pronto (ou recusado, com "Fechar"). |
| US-11 Listar e buscar PDFs | T-05, T-06 | T-05 → abrir disciplina → T-06 → digitar no campo de busca. |
| US-12 Apagar PDF | T-06, M-03 | T-06 → "Apagar" no PDF → M-03 → "Apagar" → T-06. |
| US-13 Criar sessão | T-06, M-04, T-07, T-08, T-09 | T-06 → "Nova sessão" → T-07 → "Criar sessão" → T-08 → T-09. Sessão em andamento → M-04. Nenhuma inédita → três saídas em T-08. |
| US-14 Responder questão | T-09, T-10 | T-09 → alternativa → "Confirmar" → "Próxima" → T-09 … → "Ver resultado" → T-10. |
| US-15 Ver explicação | T-09 | T-09 → "Confirmar" com erro → explicação e citação na mesma tela. |
| US-16 Retomar sessão | T-06, T-09 | T-06 → "Retomar" → T-09 na primeira questão sem resposta. Também por M-04 e T-11. |
| US-17 Encerrar sessão | T-06 ou T-09, M-05, T-06 | T-06 ou T-09 → "Encerrar" → M-05 → "Encerrar" → T-06. Também por M-04. |
| US-18 Reportar questão | T-09, M-06 | T-09 → "Questão com problema" → M-06 → "Reportar" → T-09 na próxima, ou T-10. |
| US-19 Ver histórico | T-06, T-11, T-12 | T-06 → "Histórico" → T-11 → abrir sessão → T-12. |
| US-20 Refazer as que errei | T-06 ou T-10, M-07, T-09 | T-06 ou T-10 → "Refazer as que errei" → M-07 → "Começar" → T-09, e segue como US-14 a US-18. Sessão em andamento → M-04. |
