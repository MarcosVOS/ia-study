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

## Convenções de interface

Valem para todas as telas e modais e não são repetidas neles.

- **Uma ação principal por tela.** O botão da ação que o aluno mais provavelmente quer fica em destaque (nos desenhos, `[[Assim]]`); as outras ações são botões comuns ou links.
- **Botões dizem o que fazem.** Verbo e objeto ("Apagar PDF", "Encerrar sessão"), nunca "OK" ou "Sim". Em modais de confirmação, "Cancelar" fica à esquerda e a ação destrutiva à direita, com o foco inicial em "Cancelar".
- **Teclado.** O primeiro campo de cada formulário já vem com o foco; Enter envia o formulário; Esc fecha o modal, como "Cancelar".
- **Campos de senha.** Têm "Mostrar" para ver o que foi digitado e aceitam o preenchimento do gerenciador de senhas do navegador.
- **Confirmação de sucesso.** Uma ação que fecha um modal e muda pouco na tela (criar, renomear, apagar, reportar) mostra um aviso curto no rodapé ("Disciplina criada", "Questão reportada"), que some sozinho.
- **Ações destrutivas fora do caminho.** Apagar disciplina e apagar PDF ficam num menu "⋯", longe das ações de estudo, para não serem clicadas por engano.
- **Tela estreita.** As telas funcionam na largura de um celular: as colunas viram linhas e os botões de ação ocupam a largura toda.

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
    M05 -->|confirmado, vindo de M-04| T07
    T10 -.->|refazer as que errei| M07
    T10 -->|voltar à disciplina| T06
    T10 -->|ver respostas| T12
    T10 -->|sem erros: nova sessão| T07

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
| Guarde suas disciplinas e seu        |
| histórico.                           |
|                                      |
| E-mail                               |
| [__________________________________] |
| Senha                                |
| [__________________________][Mostrar]|
| pelo menos 8 caracteres              |
|                                      |
| [[        Criar conta            ]]  |
|                                      |
| Já tem conta? Entrar                 |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto a conta é criada. |
| Vazio | — |
| Erro | E-mail inválido ou senha curta: erro no campo, mostrado ao sair do campo ou ao enviar; o erro some assim que o campo é corrigido. "pelo menos 8 caracteres" fica sempre visível, para o aluno não descobrir a regra pelo erro. E-mail já em uso: mensagem com o atalho "Recuperar senha" (T-03), que leva o e-mail já preenchido. |
| Sucesso | Vai para T-05, já logado. |

### T-02 Login

```
+--------------------------------------+
| Entrar                               |
|                                      |
| E-mail                               |
| [__________________________________] |
| Senha                Esqueci a senha |
| [__________________________][Mostrar]|
|                                      |
| [[           Entrar              ]]  |
|                                      |
| Não tem conta? Criar conta           |
+--------------------------------------+
```

"Esqueci a senha" fica junto do campo de senha, onde o aluno percebe que não lembra dela, e leva o e-mail digitado para T-03.

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto confere e-mail e senha. |
| Vazio | — |
| Erro | "E-mail ou senha inválidos", sem dizer qual dos dois, acima do formulário; o e-mail continua preenchido e a senha é apagada. Limite de tentativas atingido: "muitas tentativas, tente de novo em 15 minutos" e o atalho "Esqueci a senha". |
| Sucesso | Vai para T-05, ou para a tela que o aluno tentou abrir antes do login. |

T-02 é também o destino do logout (US-03), da exclusão de conta (US-05) e de qualquer tela aberta sem login.

### T-03 Esqueci a senha

```
+--------------------------------------+
| Recuperar senha                      |
| Enviamos um link para criar uma      |
| senha nova.                          |
|                                      |
| E-mail                               |
| [__________________________________] |
|                                      |
| [[         Enviar link           ]]  |
|                                      |
| Voltar ao login                      |
+--------------------------------------+

Depois de enviar
+--------------------------------------+
| Confira seu e-mail                   |
|                                      |
| Se aluno@exemplo.com estiver         |
| cadastrado, enviamos um link. Ele    |
| vale por 1 hora e só pode ser usado  |
| uma vez.                             |
|                                      |
| Não chegou? Veja o spam ou           |
| [Enviar de novo]                     |
|                                      |
| Voltar ao login                      |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto o pedido é enviado. |
| Vazio | — |
| Erro | E-mail em formato inválido: erro no campo. |
| Sucesso | O formulário dá lugar a "Confira seu e-mail": "se o e-mail estiver cadastrado, enviamos um link", exista a conta ou não, com o e-mail digitado (para o aluno ver se errou), a validade do link, "Enviar de novo" e "Voltar ao login". |

### T-04 Nova senha

Aberta pelo link do e-mail.

```
+--------------------------------------+
| Nova senha                           |
|                                      |
| Senha nova                           |
| [__________________________][Mostrar]|
| pelo menos 8 caracteres              |
|                                      |
| [[     Salvar e entrar           ]]  |
+--------------------------------------+
```

Um campo só, com "Mostrar", no lugar de "repita a senha": o aluno confere o que digitou sem digitar duas vezes.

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
| Não pode ser desfeito.               |
|                                      |
| Digite sua senha para confirmar      |
| [__________________________][Mostrar]|
|                                      |
| [Cancelar]   [Excluir conta de vez]  |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto a conta é excluída. |
| Vazio | — |
| Erro | Sem senha: "Excluir conta de vez" desabilitado. Senha errada: erro no campo, nada é apagado. |
| Sucesso | Vai para T-02. |

## Disciplinas

### T-05 Disciplinas

É a primeira tela depois do login.

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| Disciplinas                            [[+ Nova disciplina]] |
| [Buscar disciplina__________________]                        |
|                                                              |
| +----------------------------------------------------------+ |
| | Gestão e Qualidade de Software                         > | |
| | 5 PDFs · ● sessão em andamento                           | |
| +----------------------------------------------------------+ |
| | Banco de Dados                                         > | |
| | 3 PDFs                                                   | |
| +----------------------------------------------------------+ |
| | Redes de Computadores                                  > | |
| | Nenhum PDF ainda                                         | |
| +----------------------------------------------------------+ |
+--------------------------------------------------------------+

Sem disciplinas
+--------------------------------------------------------------+
| Disciplinas                                                  |
|                                                              |
|            Comece em três passos                             |
|            1. Crie uma disciplina                            |
|            2. Envie os PDFs da matéria                       |
|            3. Pratique com questões tiradas deles            |
|                                                              |
|            [[+ Criar primeira disciplina]]                   |
+--------------------------------------------------------------+
```

A linha inteira é clicável, não só o ">". A marca "sessão em andamento" se destaca do resto da linha, para o aluno achar onde parou.

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Lista com linhas de espera. |
| Vazio | Sem disciplinas: os três passos e o botão "+ Criar primeira disciplina"; a busca não aparece. Busca sem resultado: "Nada encontrado para 'termo'" e "Limpar busca". |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | As disciplinas, cada uma com o número de PDFs prontos ("Nenhum PDF ainda" quando é zero) e a marca "sessão em andamento" quando houver. Abrir uma leva a T-06. |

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
| Sucesso | Criar: fecha o modal e a disciplina aparece na lista, destacada por um instante, com o aviso "Disciplina criada". Renomear: fecha o modal e T-06 mostra o nome novo. |

### T-06 Disciplina

O centro do estudo de uma disciplina: a sessão em andamento, as ações de praticar e os PDFs.

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Disciplinas                                                |
| Gestão e Qualidade de Software                           [⋯] |
|                                                              |
| +----------------------------------------------------------+ |
| | Sessão em andamento · nova                               | |
| | 4 de 10 respondidas, faltam 6                            | |
| | ████████░░░░░░░░           Encerrar sessão  [[Retomar]]  | |
| +----------------------------------------------------------+ |
|                                                              |
| Praticar                                                     |
| [Nova sessão]   [Refazer as que errei (12)]                  |
| Histórico de sessões >                                       |
|                                                              |
| PDFs 5                                         [Enviar PDFs] |
| [Buscar PDF_________________________]                        |
| +- - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ |
| | ⬆  Solte os PDFs aqui. Só PDFs com texto selecionável.   | |
| +- - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ |
| +----------------------------------------------------------+ |
| | [!] aula-04-testes.pdf              (recusado)   [Fechar] | |
| |     Recusado: PDF escaneado. Só PDFs com texto selec…     | |
| | [=] aula-05-riscos.pdf              ███████░░░ 70%        | |
| |     Enviando…                                             | |
| | [=] aula-01-introducao.pdf                           [⋯]  | |
| |     24 páginas                                            | |
| | [=] aula-03-metricas.pdf          ⟳  (processando)        | |
| |     Extraindo o texto do PDF                              | |
| +----------------------------------------------------------+ |
+--------------------------------------------------------------+
```

Com sessão em andamento, a ação principal é "Retomar", dentro do bloco da sessão, e "Encerrar sessão" fica ao lado dela como ação fantasma. "Nova sessão" continua visível em "Praticar" e abre M-04. A frame `9:334` desenha "Nova sessão" como ação secundária nos dois casos, com ou sem sessão: a ação principal da tela é enviar PDFs.

Cada linha tem a marca do arquivo, o nome e, embaixo, o que o PDF está esperando: o número de páginas quando está pronto, "Enviando…" com a barra de progresso, "Extraindo o texto do PDF" com a marca _processando_, ou o motivo com a marca _recusado_. Envios em curso e PDFs recusados ficam no topo da lista, fora da ordem alfabética, para o aluno ver o que precisa da atenção dele sem rolar.

O desenho desta tela é o do Figma (frames `9:334` e `31:1333`); este texto diz o que a tela faz e quais estados ela tem (`CLAUDE.md`).

```
Sem PDFs
+--------------------------------------------------------------+
| < Disciplinas                                                |
| Gestão e Qualidade de Software                           [⋯] |
|                                                              |
| +- - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ |
| |                            ⬆                             | |
| |            Envie o primeiro PDF da disciplina            | |
| |   As questões são tiradas dele. Arraste os arquivos      | |
| |   para cá ou                                             | |
| |                   [[Escolher PDFs]]                      | |
| |   Só PDFs com texto selecionável (não escaneados).       | |
| +- - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Linhas de espera no bloco da sessão e na lista de PDFs. Um PDF sendo enviado aparece na lista com o progresso; depois do envio, fica com a marca "processando" até ficar pronto ou ser recusado. "Enviar PDFs" continua disponível. Sessão sendo preparada: o bloco da sessão mostra "preparando a sessão" com o atalho para T-08, e "Nova sessão" e "Refazer as que errei" abrem M-04. |
| Vazio | Sem PDFs: só a área "Envie o primeiro PDF", com "Escolher PDFs" e o aviso de que PDFs escaneados não servem, e sem o cabeçalho "PDFs" acima dela (frame `31:1333`); o bloco "Praticar" e a busca não aparecem, porque ainda não há o que praticar (T-07 continua avisando que precisa de um PDF, se aberta pelo endereço). Sem sessão em andamento nem sendo preparada: o bloco da sessão não aparece. Sem questões a refazer: "Refazer as que errei" desabilitado, com "nenhuma questão a refazer". Busca sem resultado: "Nada encontrado para 'termo'" e "Limpar busca". |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". Preparação terminada sem sessão depois que o aluno saiu de T-08: o bloco da sessão mostra o resultado com as mesmas saídas de T-08, na variante `Status=Failed` ("Tentar de novo") ou `Status=Exhausted` ("Refazer as que errei" e "Escolher outros PDFs"; "Enviar mais material" não aparece, porque esta é a tela da disciplina), e um botão "Fechar" que some com o aviso. Na variante `Status=Failed` sem nenhum PDF escolhido restante, porque todos foram apagados (US-12), a linha é "Os PDFs escolhidos foram apagados" e "Tentar de novo" dá lugar a "Escolher outros PDFs", que é a ação que o `Status=Exhausted` já desenha, porque não há o que enviar de novo; o estado não tem frame própria e é devido no item 0027. PDF recusado no envio (não é PDF, acima do limite de tamanho, nome repetido): a linha do envio some e uma mensagem diz o motivo. PDF recusado no processamento (escaneado, corrompido, protegido por senha, acima do limite de páginas, não pôde ser processado): a linha fica com "recusado" e o motivo, e "Fechar" a tira da lista. Envio interrompido: a linha some, "o envio falhou, tente de novo". |
| Sucesso | A sessão em andamento (com quantas questões faltam), as ações e os PDFs com nome e número de páginas. Um PDF pronto mostra o número de páginas e já está disponível para uma sessão. |

Ações:

- "Retomar" leva a T-09, na primeira questão sem resposta.
- "Encerrar sessão" abre M-05.
- "Nova sessão" leva a T-07; com uma sessão em andamento, abre M-04.
- "Refazer as que errei" abre M-07; com uma sessão em andamento, abre M-04.
- "Histórico de sessões" leva a T-11.
- O menu "⋯" da disciplina tem "Renomear" (M-01) e "Apagar disciplina" (M-02); o menu "⋯" de um PDF tem "Apagar PDF" (M-03).
- "Enviar PDFs" abre o seletor de arquivos do navegador, que aceita vários PDFs de uma vez; arrastar arquivos para a área tracejada faz o mesmo. Cada arquivo é um envio próprio, com sua linha de progresso e sua recusa.

### M-02 Apagar disciplina

```
+--------------------------------------+
| Apagar "Gestão e Qualidade de        |
| Software"?                           |
|                                      |
| Vão sumir 5 PDFs e 8 sessões, com    |
| as questões, respostas e reportes.   |
| Não pode ser desfeito.               |
|                                      |
| Para só corrigir o nome, use         |
| Renomear.                            |
|                                      |
| [Cancelar]     [Apagar disciplina]   |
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
| histórico. Não pode ser desfeito.    |
|                                      |
| [Cancelar]            [Apagar PDF]   |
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
| [[        Retomar sessão         ]]  |
| [Encerrar e criar outra]             |
| Cancelar                             |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | — |
| Vazio | — |
| Erro | — |
| Sucesso | "Retomar sessão" leva a T-09; "Encerrar e criar outra" abre M-05. Confirmado o encerramento, o aluno segue para o que tinha pedido (T-07 para "Nova sessão", M-07 para "Refazer as que errei"), sem precisar clicar de novo em T-06. |

### T-07 Nova sessão

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
| Nova sessão                                                  |
|                                                              |
| De quais PDFs?                        Desmarcar todos        |
| [x] aula-01-introducao.pdf                       24 páginas  |
| [x] aula-02-qualidade.pdf                        31 páginas  |
| [x] aula-03-metricas.pdf                         18 páginas  |
| 3 de 3 PDFs                                                  |
|                                                              |
| Quantas questões?    [ 5 ] [■10■] [ 20 ]                     |
|                                                              |
| Cancelar                              [[Criar sessão (10)]]  |
+--------------------------------------------------------------+
```

"Desmarcar todos" vira "Marcar todos" quando nenhum está marcado. O botão mostra a quantidade escolhida, para o aluno confirmar o que vai receber.

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Lista de PDFs com linhas de espera, e "Carregando os PDFs" abaixo delas; o resto do card (a quantidade e o rodapé) só aparece com a lista (frame `78:1083`). |
| Vazio | Disciplina sem PDF pronto: "Envie um PDF antes de criar uma sessão.", "As questões são tiradas dos PDFs da disciplina." e o atalho para T-06; se houver PDF processando, "espere o processamento terminar" (frame `79:1134`). |
| Erro | Nenhum PDF marcado: "Criar sessão" desabilitado, com "marque pelo menos um PDF" ao lado (frame `75:1041`). Falha ao carregar: "não foi possível carregar" e "Tentar de novo" (frame `80:1168`). |
| Sucesso | Todos os PDFs prontos marcados e quantidade 10; PDFs processando ou recusados não aparecem. "Criar sessão" leva a T-08. |

### T-08 Preparando a sessão

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
|                                                              |
|                          ◌                                   |
|              Preparando 10 questões                          |
|        a partir de 3 PDFs. Leva alguns segundos.             |
|                                                              |
|        Você pode sair desta tela; a sessão aparece           |
|        em andamento na disciplina quando ficar pronta.       |
|                                                              |
|                 [Voltar à disciplina]                        |
+--------------------------------------------------------------+

Nenhuma questão inédita
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
|                                                              |
|        Você já respondeu tudo o que estes PDFs rendem        |
|                                                              |
|        [[Refazer as que errei (12)]]                         |
|        [Escolher outros PDFs]                                |
|        [Enviar mais material]                                |
+--------------------------------------------------------------+
```

As três saídas vêm em ordem de utilidade: refazer os erros é o que mais ajuda quem esgotou o material. Sem questões a refazer, essa saída fica desabilitada com "nenhuma questão a refazer", e "Enviar mais material" passa a ser a principal.

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | "Preparando a sessão" enquanto as questões são geradas. Sair da tela não interrompe a preparação; o resultado aparece depois em T-06. |
| Vazio | Nenhuma questão inédita (material esgotado): a sessão não é criada, e aparecem três saídas: "Refazer as que errei" (M-07), "Escolher outros PDFs" (T-07) e "Enviar mais material" (T-06). |
| Erro | Falha na geração: a sessão não é criada, "não foi possível preparar a sessão" e "Tentar de novo" (frame `74:1008`). Falha sem nenhum PDF escolhido restante, porque todos foram apagados (US-12): a mesma composição de `74:1008` com "Os PDFs escolhidos foram apagados" e, no lugar de "Tentar de novo", que não teria o que enviar, as saídas que os outros estados já desenham - "Escolher outros PDFs" (T-07, como em `10:638`) e "Voltar à disciplina" (como em `10:588`); o estado não tem frame própria e é devido no item 0027. Fechar o aviso é de T-06, que é onde ele fica depois que o aluno sai desta tela. |
| Sucesso | Vai para T-09, na primeira questão, sozinha, sem o aluno clicar. Com menos questões inéditas que as pedidas, T-09 abre com o aviso "a sessão tem 4 questões: o material não rendeu mais questões inéditas", que o aluno fecha. |

### T-09 Questão

A mesma tela antes e depois da resposta.

```
Antes de responder
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software (progresso salvo)       [⋯] |
| Questão 3 de 10                                              |
| ██████░░░░░░░░░░░░░░                                         |
|                                                              |
| Qual característica da ISO/IEC 25010 trata da facilidade     |
| de modificar o software?                                     |
|                                                              |
| +----------------------------------------------------------+ |
| | A  Usabilidade                                           | |
| +----------------------------------------------------------+ |
| |▌B  Manutenibilidade                          (escolhida) | |
| +----------------------------------------------------------+ |
| | C  Portabilidade                                         | |
| +----------------------------------------------------------+ |
| | D  Confiabilidade                                        | |
| +----------------------------------------------------------+ |
|                                                              |
|                                            [[Confirmar]]     |
+--------------------------------------------------------------+

Depois de um acerto
+--------------------------------------------------------------+
| Questão 3 de 10                                              |
| ██████░░░░░░░░░░░░░░                                         |
|                                                              |
| | A  Usabilidade                                           | |
| |✓ B  Manutenibilidade                     Você acertou    | |
| | C  Portabilidade                                         | |
| | D  Confiabilidade                                        | |
|                                                              |
|                                            [[Próxima →]]     |
+--------------------------------------------------------------+

Depois de um erro
+--------------------------------------------------------------+
| Questão 3 de 10                                              |
| ██████░░░░░░░░░░░░░░                                         |
|                                                              |
| |✗ A  Usabilidade                          Sua resposta    | |
| |✓ B  Manutenibilidade                     Resposta certa  | |
| | C  Portabilidade                                         | |
| | D  Confiabilidade                                        | |
|                                                              |
| +----------------------------------------------------------+ |
| | Por que é B                                              | |
| | A manutenibilidade reúne modificabilidade,               | |
| | testabilidade...                                         | |
| | Fonte: aula-02-qualidade.pdf, página 14                  | |
| +----------------------------------------------------------+ |
|                                                              |
|                                            [[Próxima →]]     |
+--------------------------------------------------------------+
```

A alternativa inteira é clicável, não só o círculo. Certo e errado não dependem só da cor: levam ✓ ou ✗ e o texto ao lado. Depois da resposta, o foco vai para "Próxima", e Enter avança.

Teclado: 1 a 4 (ou A a D) escolhem a alternativa, Enter confirma e, depois, avança.

O menu "⋯" tem "Questão com problema" (M-06) e "Encerrar sessão" (M-05), longe de "Confirmar" e "Próxima", para não serem clicados por engano no ritmo das respostas.

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Busca a questão; depois de "Confirmar", botão desabilitado enquanto a resposta é gravada. |
| Vazio | — |
| Erro | Nenhuma alternativa escolhida: "Confirmar" desabilitado. Falha ao gravar a resposta: "não foi possível gravar a resposta" e "Tentar de novo", com a alternativa escolhida mantida. |
| Sucesso | Acerto: "Você acertou" e "Próxima", sem explicação. Erro: a resposta marcada como erro, a resposta certa, a explicação com a fonte (PDF e página) e "Próxima". As alternativas ficam travadas: a resposta não pode mais ser trocada. Na última questão, "Próxima" vira "Ver resultado" e leva a T-10. |

Ações:

- "Questão com problema", no menu "⋯", abre M-06, antes ou depois de responder.
- "Encerrar sessão", no menu "⋯", abre M-05.
- "< Gestão e Qualidade de Software" volta a T-06 sem encerrar: a sessão fica em andamento (US-16), e "(progresso salvo)" diz isso ao aluno antes de ele sair.

### M-06 Reportar questão

```
+--------------------------------------+
| Questão com problema                 |
|                                      |
| ( ) Gabarito errado                  |
| ( ) Fora do material                 |
| ( ) Confusa                          |
|                                      |
| A questão sai da sessão e do         |
| histórico e não volta a aparecer. O  |
| reporte não pode ser desfeito.       |
|                                      |
| [Cancelar]      [Reportar e pular]   |
+--------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto o reporte é gravado. |
| Vazio | — |
| Erro | Nenhum motivo escolhido: "Reportar" desabilitado. Falha ao gravar: "não foi possível reportar" e "Tentar de novo". |
| Sucesso | Aviso "Questão reportada" e T-09 segue para a próxima questão; se era a última sem resposta, vai para T-10. |

### M-05 Encerrar sessão

```
+--------------------------------------+
| Encerrar a sessão?                   |
|                                      |
| Você respondeu 4 de 10. As respostas |
| ficam no histórico; as 6 questões    |
| sem resposta voltam a ser inéditas.  |
|                                      |
| Para parar e continuar depois, não   |
| precisa encerrar: só saia da tela.   |
|                                      |
| [Cancelar]      [Encerrar sessão]    |
+--------------------------------------+
```

Sem nenhuma resposta, o texto diz que a sessão vai ser apagada. A linha "só saia da tela" evita que o aluno encerre a sessão quando só queria uma pausa.

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Botão desabilitado enquanto encerra. |
| Vazio | — |
| Erro | Falha ao encerrar: "não foi possível encerrar" e "Tentar de novo". |
| Sucesso | Vai para T-06, sem o bloco da sessão em andamento, com o aviso "Sessão encerrada". Aberto por M-04, segue para o que o aluno tinha pedido (T-07 ou M-07). |

### T-10 Resultado

```
+--------------------------------------------------------------+
| IA Study                                     [Conta] [Sair]  |
+--------------------------------------------------------------+
| < Gestão e Qualidade de Software                             |
| Sessão concluída                                             |
|                                                              |
|                 7 de 9                                       |
|                 acertos                                      |
|                                                              |
|     7 acertos      2 erros     1 reportada (não conta)       |
|                                                              |
| [[Refazer as que errei]]                                     |
| [Ver respostas]                                              |
| Voltar à disciplina                                          |
+--------------------------------------------------------------+
```

| Estado | O que aparece |
| ------ | ------------- |
| Carregando | Busca o resultado. |
| Vazio | Sessão concluída sem nenhuma resposta (todas reportadas, ou encerrada antes da primeira): no lugar do placar, "Nenhuma questão respondida", e a ação principal é "Nova sessão". |
| Erro | Falha ao carregar: "não foi possível carregar" e "Tentar de novo". |
| Sucesso | Acertos sobre questões respondidas (questões reportadas não contam), com acertos, erros e reportadas separados, cada um na sua cor e sem marca (frame `10:980`). Com erro, a ação principal é "Refazer as que errei" (M-07). Sem erro, "Refazer as que errei" não aparece, a tela diz "Você acertou todas" e a ação principal é "Nova sessão" (T-07). "Ver respostas" leva a T-12 desta sessão. |

## Histórico e refazer

### M-07 Refazer as que errei

```
+--------------------------------------+
| Refazer as que errei                 |
|                                      |
| Você tem 12 questões a refazer.      |
| Ao acertar, a questão sai da lista.  |
|                                      |
| Quantas?   [ 5 ] [■10■] [ 20 ]       |
|                                      |
| [Cancelar]            [[Começar]]    |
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
| +----------------------------------------------------------+ |
| | 24/10/2026 · Nova · ● em andamento           [[Retomar]] | |
| | 3 acertos de 4 respondidas                               | |
| +----------------------------------------------------------+ |
| | 23/10/2026 · Refazer · concluída                       > | |
| | 5 acertos de 6 respondidas                               | |
| +----------------------------------------------------------+ |
| | 22/10/2026 · Nova · concluída                          > | |
| | 7 acertos de 9 respondidas                               | |
| +----------------------------------------------------------+ |
+--------------------------------------------------------------+
```

A linha inteira abre T-12; a sessão em andamento tem também "Retomar", à vista, sem precisar abrir o detalhe. O tipo e o estado são marcas de estado ao lado da data: o tipo é neutro, "em andamento" leva o destaque e "concluída" leva o verde.

O desenho desta tela é o do Figma (frame `16:1012`); este texto diz o que a tela faz e quais estados ela tem (`CLAUDE.md`).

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
| Sessão de 22/10/2026 · Nova · 7 acertos de 9                 |
|                                                              |
| (Errou)                                                      |
| 1. Qual característica da ISO/IEC 25010 trata da             |
|    facilidade de modificar o software?                       |
|    (A) Usabilidade                     Sua resposta    ✗     |
|    (B) Manutenibilidade                Resposta certa  ✓     |
|    (C) Portabilidade                                         |
|    (D) Confiabilidade                                        |
|    EXPLICAÇÃO                                                |
|    A manutenibilidade reúne...                               |
|    [=] aula-02-qualidade.pdf · página 14                     |
|                                                              |
| (Acertou)                                                    |
| 2. O que mede a complexidade ciclomática?                    |
|    Sua resposta: C. Caminhos…            Ver explicação      |
+--------------------------------------------------------------+
```

Erros vêm abertos, com as quatro alternativas, a explicação e a citação à vista; acertos vêm fechados, com "Ver explicação" para abrir a explicação da questão. Assim o aluno revisa primeiro o que errou sem rolar por tudo. "<" volta à tela de onde o aluno veio: T-11, ou T-10 se abriu por "Ver respostas".

O desenho desta tela é o do Figma (frame `16:1121`); este texto diz o que a tela faz e quais estados ela tem (`CLAUDE.md`).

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
| US-05 Excluir conta | T-13, M-08, T-02 | Cabeçalho → "Conta" → T-13 → "Excluir conta" → M-08 → senha → "Excluir conta de vez" → T-02. |
| US-06 Criar disciplina | T-05, M-01 | T-05 → "+ Nova disciplina" → M-01 → "Salvar" → T-05. |
| US-07 Listar e buscar disciplinas | T-05 | T-05 → digitar no campo de busca. |
| US-08 Renomear disciplina | T-06, M-01 | T-06 → "Renomear" → M-01 → "Salvar" → T-06. |
| US-09 Apagar disciplina | T-06, M-02, T-05 | T-06 → "⋯" → "Apagar disciplina" → M-02 → "Apagar disciplina" → T-05. |
| US-10 Enviar PDF | T-06 | T-06 → "Enviar PDFs" (ou arrastar os arquivos) → seletor de arquivos → progresso na lista → "processando" → PDF pronto (ou recusado, com "Fechar"). |
| US-11 Listar e buscar PDFs | T-05, T-06 | T-05 → abrir disciplina → T-06 → digitar no campo de busca. |
| US-12 Apagar PDF | T-06, M-03 | T-06 → "⋯" no PDF → "Apagar PDF" → M-03 → "Apagar PDF" → T-06. |
| US-13 Criar sessão | T-06, M-04, T-07, T-08, T-09 | T-06 → "Nova sessão" → T-07 → "Criar sessão" → T-08 → T-09. Sessão em andamento → M-04. Nenhuma inédita → três saídas em T-08. |
| US-14 Responder questão | T-09, T-10 | T-09 → alternativa → "Confirmar" → "Próxima" → T-09 … → "Ver resultado" → T-10. |
| US-15 Ver explicação | T-09 | T-09 → "Confirmar" com erro → explicação e citação na mesma tela. |
| US-16 Retomar sessão | T-06, T-09 | T-06 → "Retomar" → T-09 na primeira questão sem resposta. Também por M-04 e T-11. |
| US-17 Encerrar sessão | T-06 ou T-09, M-05, T-06 | T-06 ou T-09 ("⋯") → "Encerrar sessão" → M-05 → "Encerrar sessão" → T-06. Também por M-04. |
| US-18 Reportar questão | T-09, M-06 | T-09 → "⋯" → "Questão com problema" → M-06 → "Reportar e pular" → T-09 na próxima, ou T-10. |
| US-19 Ver histórico | T-06, T-11, T-12 | T-06 → "Histórico de sessões" → T-11 → abrir sessão → T-12. Também T-10 → "Ver respostas" → T-12. |
| US-20 Refazer as que errei | T-06 ou T-10, M-07, T-09 | T-06 ou T-10 → "Refazer as que errei" → M-07 → "Começar" → T-09, e segue como US-14 a US-18. Sessão em andamento → M-04. |
