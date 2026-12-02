# Diagramas de sequência

Os fluxos críticos do MVP, passo a passo, com o que cada passo lê e grava. Organizados pelas mesmas funcionalidades de `docs/user-stories.md`; cada diagrama aponta para as stories que descreve. Os fluxos sem diagrama estão na tabela do fim, com o que leem e gravam.

Fontes: `docs/user-stories.md`, `docs/domain-model.md`, `docs/requirements.md` e os ADRs 0006, 0007, 0008, 0009, 0013 e 0018.

## Convenções

- **Participantes** são processos, não arquivos: o front-end (ADR-0011), a API, os dois workers (ADR-0008), o PostgreSQL, o armazenamento de PDFs (ADR-0007), o provedor de IA e o servidor de e-mail.
- **Leituras e gravações** usam o nome da tabela: o identificador do glossário no plural (`documents`, `quiz_questions`), como os ADRs já fazem com `sessions`, `password_resets` e `login_attempts`. O modelo de dados (`docs/data-model.md`) cria uma tabela para cada nome que aparece aqui. A tabela de ligação `quiz_preparation_documents` (os PDFs escolhidos numa preparação) é o único nome que não vem direto do glossário.
- **A fila** é o River (ADR-0009), com as tabelas dele (`river_job`). "Cria job" quer dizer inserir o job **na mesma transação** que o dado que o motiva (regra 1 do ADR-0008).
- **Rotas** ficam para o `docs/api-map.md`. Aqui aparecem só o método e a ação. Os códigos de erro seguem o ADR-0013.
- **`BEGIN … COMMIT`** marca o que é atômico. Fora dele, cada leitura é independente.
- Todo fluxo com login começa por [Requisição autenticada](#requisição-autenticada), omitida nos diagramas seguintes.

## Contas

### Requisição autenticada

Toda rota, exceto criar conta, login, recuperar senha e redefinir senha (RF-05). ADR-0006.

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL

    F->>API: qualquer requisição, com o cookie da sessão de login
    alt POST, PATCH ou DELETE com Origin de outro site
        API-->>F: 403
    end
    API->>DB: lê sessions pelo hash do id do cookie
    alt não existe, ou sem uso há 30 dias (RNF-22)
        API->>DB: apaga sessions (se existir)
        API-->>F: 401 unauthenticated, front leva ao login (RF-05)
    else último uso há mais de 1 hora
        API->>DB: grava sessions.last_used_at
    end
    Note over API: segue a rota com o user_id da sessão de login. Todo id recebido na rota é lido junto com o dono, e o de outro aluno responde 404 (RF-39)
```

### Criar conta (US-01)

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL

    F->>API: POST criar conta (e-mail, senha)
    alt e-mail inválido ou senha com menos de 8 caracteres
        API-->>F: 422 com o campo em errors
    end
    API->>DB: lê users pelo e-mail
    alt já existe
        API-->>F: 409 e-mail em uso (RF-02)
    end
    Note over API: hash da senha com Argon2id, fora da transação
    API->>DB: BEGIN
    API->>DB: grava users (e-mail, hash da senha)
    API->>DB: grava sessions (hash do id, user_id)
    API->>DB: COMMIT
    Note over DB: dois cadastros simultâneos com o mesmo e-mail: o índice único em users recusa o segundo, que responde 409
    API-->>F: 201, cookie da sessão de login, vai para T-05
```

### Login (US-02)

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL

    F->>API: POST login (e-mail, senha)
    API->>DB: lê login_attempts do e-mail nos últimos 15 min
    alt 5 falhas ou mais (RNF-19)
        API-->>F: 429 com Retry-After, exista a conta ou não
    end
    API->>DB: lê users pelo e-mail
    Note over API: confere a senha com Argon2id. Sem conta, confere contra um hash fixo, para o tempo de resposta não revelar se o e-mail existe
    alt conta inexistente ou senha errada
        API->>DB: grava login_attempts (e-mail, data)
        API-->>F: 401 invalid_credentials (RF-03)
    else senha certa
        API->>DB: BEGIN
        API->>DB: grava sessions (hash do id, user_id)
        API->>DB: apaga login_attempts do e-mail
        API->>DB: COMMIT
        API-->>F: 201, cookie da sessão de login, vai para T-05 ou para a tela pedida antes
    end
```

O login certo zera as falhas do e-mail. O RNF-19 não diz se zera; é o comportamento padrão de um limite de tentativas e fica assim até alguém discordar.

### Logout (US-03)

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL

    F->>API: DELETE logout
    API->>DB: apaga sessions pelo hash do id do cookie
    API-->>F: 204, apaga o cookie, vai para T-02
    Note over F,API: sem sessão de login válida, responde 204 do mesmo jeito: o resultado é o mesmo
```

### Recuperar senha (US-04)

Duas partes: pedir o link e redefinir a senha. O token em claro **nunca é gravado**, nem no banco nem na fila: quem gera o token é o worker, na hora de enviar o e-mail, e o banco guarda só o hash (ADR-0006).

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL
    participant W as Worker de PDFs
    participant SMTP as Servidor de e-mail

    Note over F,SMTP: Pedir o link (T-03)
    F->>API: POST pedir recuperação (e-mail)
    API->>DB: cria job password_reset_request na fila email (e-mail normalizado)
    Note over API: não lê nenhuma tabela: com ou sem conta, os mesmos comandos, e o tempo não revela a conta
    API-->>F: 202, sempre a mesma resposta (RF-06)

    W->>DB: pega o job password_reset_request
    W->>DB: BEGIN
    W->>DB: lê e trava users pelo e-mail
    opt conta existe
        W->>DB: conta password_resets do aluno criados na última hora
        opt menos de 3 (RNF-20)
            W->>DB: grava password_resets (user_id, sem token ainda)
            W->>DB: cria job password_reset_email na fila email (password_reset_id)
        end
    end
    W->>DB: COMMIT

    W->>DB: pega o job password_reset_email
    Note over W: gera o token de 256 bits
    W->>DB: grava password_resets.token_hash e expires_at = agora + 1 h (RNF-21)
    W->>SMTP: envia o e-mail com o link e o token
    alt envio falhou
        Note over W,DB: nova tentativa gera outro token e sobrescreve o hash, o link do envio anterior nunca chegou
    else enviado
        W->>DB: conclui o job
    end

    Note over F,SMTP: Redefinir a senha (T-04)
    F->>API: POST conferir o link (token no corpo)
    API->>DB: lê password_resets pelo hash do token
    alt não existe, expirado ou já usado
        API-->>F: 404, "este link não vale mais" com o atalho para T-03
    end
    API-->>F: 204, mostra o formulário
    F->>API: POST nova senha (token, senha)
    Note over API: hash da senha nova com Argon2id, fora da transação
    API->>DB: BEGIN
    API->>DB: lê e trava password_resets pelo hash do token
    alt expirado ou já usado
        API->>DB: ROLLBACK
        API-->>F: 404, link não vale mais
    end
    API->>DB: grava users.password_hash
    API->>DB: grava used_at em todos os password_resets não usados do aluno
    API->>DB: apaga todas as sessions do aluno (RF-07)
    API->>DB: grava sessions (nova, para entrar já logado)
    API->>DB: COMMIT
    API-->>F: 201, cookie da sessão de login nova, vai para T-05
```

Duas abas com o mesmo link: a trava na linha do link faz a segunda ver `used_at` gravado e responder 404. Dois pedidos da mesma conta ao mesmo tempo: a trava na linha de `users` faz o segundo job contar o link do primeiro, e o limite de 3 por hora se mantém.

### Excluir conta (US-05)

Mesmo desenho de [Apagar PDF](#apagar-pdf-us-12), sem a parte da sessão em andamento:

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL
    participant W as Worker de PDFs
    participant S3 as Armazenamento de PDFs

    F->>API: POST excluir conta (senha)
    API->>DB: lê users.password_hash
    alt senha errada
        API-->>F: 422, senha errada no campo, nada é apagado
    end
    API->>DB: BEGIN
    API->>DB: lê os ids de documents do aluno (chaves dos objetos)
    API->>DB: apaga users, e em cascata sessions, password_resets, subjects e tudo deles
    API->>DB: apaga login_attempts do e-mail
    API->>DB: cria job na fila documents (apagar objetos, com as chaves)
    API->>DB: COMMIT
    API-->>F: 204, apaga o cookie, vai para T-02
    W->>DB: pega o job
    W->>S3: apaga os objetos
    W->>DB: conclui o job
```

## PDFs

### Enviar PDF (US-10)

O envio responde na hora com o PDF "processando"; o resultado chega pelo canal de eventos (ADR-0018). O objeto é gravado antes do PDF no banco, então nunca existe PDF sem objeto (ADR-0007).

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL
    participant S3 as Armazenamento de PDFs
    participant W as Worker de PDFs

    F->>API: POST enviar PDF (subject_id, arquivo)
    API->>DB: lê subjects (dono)
    alt não é PDF ou maior que 20 MB (RNF-07)
        API-->>F: 415 ou 413, nada é gravado
    end
    API->>DB: lê documents da disciplina com o mesmo nome, processando ou prontos
    alt nome repetido
        API-->>F: 409, nada é gravado
    end
    Note over API: o arquivo inteiro já chegou. Envio interrompido antes disso não grava nada (RF-15)
    Note over API: gera o id do PDF (UUIDv7, ADR-0012)
    API->>S3: grava o objeto, chave derivada do id
    API->>DB: BEGIN
    API->>DB: grava documents (status processing)
    API->>DB: cria job na fila documents (processar, document_id)
    API->>DB: COMMIT
    Note over API,DB: falha no banco depois do objeto: sobra um objeto sem PDF, que a limpeza apaga em 24 h. Nome repetido por envio simultâneo: o índice único recusa, 409
    API-->>F: 201, linha "processando" em T-06

    W->>DB: pega o job (prazo marcado, commit antes do trabalho)
    W->>DB: lê documents
    alt PDF apagado enquanto esperava
        W->>DB: conclui o job, nada a fazer
    end
    W->>S3: lê o objeto
    Note over W: extrai o texto de cada página
    alt escaneado, corrompido, protegido ou acima de 300 páginas
        W->>DB: BEGIN
        W->>DB: grava documents (status rejected, rejection_reason)
        W->>DB: NOTIFY document.updated
        W->>DB: conclui o job, COMMIT
    else extração falhou por erro (não pelo PDF)
        Note over W,DB: nova tentativa, até 3. Na última, documents vira rejected com "não foi possível processar, tente de novo" (ADR-0008)
    else texto extraído
        W->>DB: BEGIN
        W->>DB: lê e trava documents, ainda existe?
        W->>DB: grava pages (number, text), uma por página
        W->>DB: grava documents (status ready, page_count)
        W->>DB: NOTIFY document.updated
        W->>DB: conclui o job, COMMIT
    end
```

O aviso chega ao front-end pelo [canal de eventos](#canal-de-eventos-adr-0018).

### Apagar PDF (US-12)

A operação que mexe em mais tabelas. Tudo no banco é uma transação: o PDF some junto com o ajuste da sessão em andamento, da sessão concluída e da preparação que o usavam.

A ordem das travas é o que cada uma serializa. A linha da disciplina vem primeiro, porque é a trava que criar sessão e criar preparação pegam antes de escolher PDFs (invariante 8): sem ela, uma preparação sendo criada ao mesmo tempo inseriria uma escolha apontando para a linha que esta transação apaga e quebraria na chave estrangeira. Depois, as sessões que têm questões desse PDF - e não as da disciplina toda -, porque responder, reportar e encerrar travam só a linha da sessão: é sob essa trava que as contagens do desfecho não leem uma escrita pela metade. Uma sessão concluída não está "em andamento" e é ajustada do mesmo jeito. A leitura dos quizzes vem **depois** da trava da disciplina, e não antes: uma sessão nasce sob essa trava, então uma leitura feita antes dela não veria a sessão recém-nascida e a deixaria para trás sem nenhuma questão, em andamento, bloqueando a disciplina (invariante 8).

A última das quatro é a linha da preparação, e ela vem **antes** de apagar o PDF, não depois. O worker de questões ([Preparar sessão](#preparar-sessão-us-13)) percorre as duas na ordem oposta: trava a preparação e então grava a sessão, cujas `quiz_questions` apontam para questões dos PDFs escolhidos e tomam um *key share* de cada uma dessas linhas de `questions`. Chegar à preparação só depois da cascata deixaria esta transação segurando justamente essas linhas enquanto espera a linha que o worker segura, e o PostgreSQL encerra isso como `deadlock detected` - um 500 para quem não fez nada errado. Tomada antes, quem pegar a linha faz o outro esperar e depois ler o que ela deixou.

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL
    participant W as Worker de PDFs
    participant S3 as Armazenamento de PDFs

    F->>API: DELETE PDF (document_id)
    API->>DB: BEGIN
    API->>DB: lê documents com subjects (dono), senão 404
    API->>DB: trava subjects (serializa com criar sessão e criar preparação)
    API->>DB: lê os quizzes com questões desse PDF
    API->>DB: trava esses quizzes (serializa com responder, reportar e encerrar)
    API->>DB: trava quiz_preparations da disciplina (serializa com o worker de questões)
    API->>DB: apaga documents, e em cascata pages, questions, options, reports, quiz_questions que as apresentam e answers
    API->>DB: apaga quiz_preparation_documents desse PDF
    loop cada sessão que tinha questões desse PDF
        alt não sobrou quiz_questions
            API->>DB: apaga quizzes
        else em andamento, sem questão que falta
            API->>DB: grava quizzes (status completed)
        else concluída, sem nenhuma answers
            API->>DB: apaga quizzes, sai do histórico
        end
        opt a sessão continua existindo
            API->>DB: renumera quiz_questions.position de 1 em diante, sem buracos (invariante 11)
        end
    end
    opt preparação running sem nenhum PDF escolhido restante
        API->>DB: grava quiz_preparations (status failed)
        API->>DB: NOTIFY quiz_preparation.updated
    end
    API->>DB: cria job na fila documents (apagar objeto, chave)
    API->>DB: COMMIT
    API-->>F: 204, T-06 sem o PDF, bloco da sessão atualizado
    W->>DB: pega o job
    W->>S3: apaga o objeto
    W->>DB: conclui o job
```

O worker que estava processando ou preparando com esse PDF não é interrompido. Ele confere, na transação em que grava o resultado, se o PDF e a preparação ainda existem (ver [Enviar PDF](#enviar-pdf-us-10) e [Preparar sessão](#preparar-sessão-us-13)).

Apagar um PDF recusado (o "Fechar" do aviso, US-10) é este mesmo fluxo, sem sessão a ajustar. Apagar uma disciplina (US-09) também: apaga `subjects` em cascata e cria um job com as chaves de todos os PDFs dela.

## Sessão de questões

### Preparar sessão (US-13)

A operação principal. A preparação reaproveita primeiro as questões inéditas que os PDFs escolhidos já têm e só gera com a IA as que faltam. A sessão nasce inteira numa transação, com todas as questões, ou não nasce (invariante 9).

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL
    participant Q as Worker de questões
    participant IA as Provedor de IA

    F->>API: POST nova sessão (subject_id, document_ids, quantidade 5, 10 ou 20)
    API->>DB: BEGIN
    API->>DB: lê e trava subjects (dono), senão 404
    API->>DB: lê quizzes em andamento e quiz_preparations running da disciplina
    alt existe alguma das duas (RF-25)
        API->>DB: ROLLBACK
        API-->>F: 409, abre M-04
    end
    API->>DB: lê documents escolhidos: todos prontos e da disciplina?
    alt algum não está
        API->>DB: ROLLBACK
        API-->>F: 422
    end
    API->>DB: apaga quiz_preparations failed ou exhausted da disciplina (o aviso antigo)
    API->>DB: grava quiz_preparations (status running, requested_count)
    API->>DB: grava quiz_preparation_documents
    API->>DB: cria job na fila quiz_preparation (quiz_preparation_id)
    API->>DB: COMMIT
    API-->>F: 202, vai para T-08

    Q->>DB: pega o job (prazo marcado, commit antes do trabalho)
    Q->>DB: lê quiz_preparations e quiz_preparation_documents
    Q->>DB: lê questions inéditas dos PDFs escolhidos (sem answers, sem reports)
    Note over Q: k = inéditas reaproveitadas, até a quantidade pedida
    opt k menor que a pedida
        Q->>DB: lê pages dos PDFs escolhidos e os enunciados das questions que eles já têm
        Q->>IA: gera as questões que faltam, sem repetir as que já existem
        IA-->>Q: questões, cada uma com 4 alternativas, gabarito, explicação e página
        Note over Q: descarta a questão malformada: sem 4 alternativas, sem exatamente um gabarito, ou com página fora do PDF (invariantes 5 e 6)
    end
    alt a IA falhou
        Note over Q,DB: nova tentativa, até 3 (ADR-0008). Na última, grava quiz_preparations failed, NOTIFY quiz_preparation.updated e conclui o job
    else
        Q->>DB: BEGIN
        Q->>DB: lê e trava quiz_preparations e quiz_preparation_documents
        alt preparação não existe mais ou não está running (disciplina apagada, ou PDF apagado deixou failed)
            Q->>DB: conclui o job, COMMIT, descarta o resultado
        end
        Note over Q: descarta as questões de PDFs que saíram da escolha durante a geração
        alt nenhuma questão
            Q->>DB: grava quiz_preparations (status exhausted)
        else de 1 até a quantidade pedida
            Q->>DB: grava questions e options das geradas
            Q->>DB: grava quizzes (kind new, in_progress, requested_count, tokens e custo de IA)
            Q->>DB: grava quiz_questions, posições de 1 a n
            Q->>DB: apaga quiz_preparations e quiz_preparation_documents
        end
        Q->>DB: NOTIFY quiz_preparation.updated
        Q->>DB: conclui o job, COMMIT
    end
```

"Tentar de novo", depois de uma falha, é o mesmo POST: apaga a preparação `failed` e cria outra com a mesma escolha, que o front-end já tem.

O aviso chega ao front-end pelo [canal de eventos](#canal-de-eventos-adr-0018); com a sessão criada, o front-end busca a sessão e abre T-09. O custo de IA fica gravado na sessão que a preparação gerou (ADR-0015).

**Em aberto, para o ADR do provedor de IA** (spike 0016 do backlog): quanto do texto dos PDFs vai em cada chamada (300 páginas por PDF não cabem inteiras em qualquer modelo) e como a IA evita repetir uma questão que já existe. O diagrama fixa só o que vale para qualquer resposta: os enunciados existentes entram na chamada, e o que volta é conferido antes de gravar. O custo de uma preparação que falhou também fica em aberto: não há sessão para guardá-lo.

### Responder questão (US-14, US-15)

Síncrono, sem IA (RF-28). A resposta e a conclusão da sessão são atômicas, e duas confirmações seguidas da mesma questão gravam uma resposta só.

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL

    F->>API: POST responder (quiz_question_id, option_id)
    API->>DB: BEGIN
    API->>DB: lê quiz_questions com quizzes e subjects (dono), senão 404
    API->>DB: trava quizzes
    alt sessão não está em andamento (invariante 16)
        API->>DB: ROLLBACK
        API-->>F: 409
    end
    API->>DB: lê a primeira quiz_questions da sessão sem answers e sem reports
    alt não é esta (pular ou repetir, RF-26)
        API->>DB: ROLLBACK
        API-->>F: 409, resposta já gravada ou fora de ordem
    end
    API->>DB: lê options pelo id, é da questão?
    alt não é
        API->>DB: ROLLBACK
        API-->>F: 422
    end
    Note over API: acerto = options.is_answer_key (RF-28)
    API->>DB: grava answers (quiz_question_id, option_id, is_correct, answered_at)
    API->>DB: lê se sobra quiz_questions sem answers e sem reports
    opt não sobra
        API->>DB: grava quizzes (status completed) (RF-30)
    end
    API->>DB: COMMIT
    opt erro
        API->>DB: lê o gabarito em options, questions.explanation e a citação (pages.number, documents.name)
    end
    API-->>F: 201, acerto ou erro, com gabarito, explicação e citação no erro, e se a sessão concluiu
```

Reportar uma questão (US-18) segue o mesmo desenho: trava a sessão, grava `reports` (no máximo um por questão, invariante 17) e conclui a sessão se não sobra questão que falta.

### Canal de eventos (ADR-0018)

Como o aviso do worker chega à tela, nos dois fluxos em segundo plano: [Enviar PDF](#enviar-pdf-us-10) e [Preparar sessão](#preparar-sessão-us-13).

```mermaid
sequenceDiagram
    participant F as Front-end
    participant API
    participant DB as PostgreSQL
    participant W as Worker

    F->>API: GET canal de eventos (text/event-stream)
    Note over API: registra a conexão com o user_id da sessão de login
    F->>API: GET estado atual da tela (ao conectar e a cada reconexão)
    W->>DB: NOTIFY document.updated ou quiz_preparation.updated, na transação da mudança
    DB-->>API: aviso, pela conexão dedicada com LISTEN
    API->>DB: lê o dono (documents ou quiz_preparations com subjects)
    API-->>F: evento (tipo, id, estado novo), só nas conexões do dono
    F->>API: GET a rota de sempre, o evento não é a fonte de verdade
```

O aviso precisa levar o `user_id` junto, para a API não ler o dono a cada evento. É uma escolha do plano; o diagrama mostra a leitura para deixar claro que o filtro é por dono.

## Tarefas periódicas

De hora em hora, na fila `documents` (ADR-0008, regra 7).

```mermaid
sequenceDiagram
    participant W as Worker de PDFs
    participant DB as PostgreSQL
    participant S3 as Armazenamento de PDFs

    W->>DB: apaga sessions sem uso há 30 dias (RNF-22)
    W->>DB: apaga password_resets vencidos ou usados
    W->>DB: apaga login_attempts com mais de 15 min
    W->>S3: lista objetos com mais de 24 h
    W->>DB: lê documents pelos ids das chaves
    W->>S3: apaga os objetos sem PDF (ADR-0007)
    Note over W,DB: os jobs terminados há 7 dias o próprio River apaga
```

## Fluxos sem diagrama

Uma leitura ou gravação simples, ou o mesmo desenho de um diagrama acima. Todos passam por [Requisição autenticada](#requisição-autenticada).

| Fluxo | Stories | Lê | Grava |
| ----- | ------- | -- | ----- |
| Criar e renomear disciplina | US-06, US-08 | `subjects` (nome repetido) | `subjects`; o índice único recusa o nome repetido por envio simultâneo, 409 |
| Listar disciplinas | US-07 | `subjects`, `documents` prontos (contagem), `quizzes` em andamento e `quiz_preparations` running | — |
| Apagar disciplina | US-09 | `subjects`; antes, na confirmação, a contagem de `documents` e `quizzes` | Como [Apagar PDF](#apagar-pdf-us-12): cascata a partir de `subjects` e job para apagar os objetos |
| Listar PDFs | US-11 | `documents` | — |
| Abrir a disciplina (T-06) | US-13, US-16, US-20 | `quizzes` em andamento com as questões que faltam, `quiz_preparations` com o estado, contagem de questões a refazer | — |
| Fechar o aviso da preparação | US-13 | `quiz_preparations` failed ou exhausted | apaga `quiz_preparations` e `quiz_preparation_documents` |
| Retomar sessão | US-16 | `quizzes`, a primeira `quiz_questions` sem `answers` e sem `reports`, `questions`, `options` | — |
| Encerrar sessão | US-17 | `quizzes` (trava), `answers` | apaga `quiz_questions` sem `answers` e sem `reports`, que são sempre as últimas posições; `quizzes` vira completed, ou é apagada se não tem `answers` |
| Reportar questão | US-18 | `quiz_questions`, `quizzes` (trava), `reports` | `reports`; `quizzes` completed se não sobra questão que falta |
| Histórico e detalhe da sessão | US-19 | `quizzes`, `quiz_questions`, `answers`, `questions`, `options`, `pages`, `documents`, `reports` (para excluir) | — |
| Refazer as que errei | US-20 | `subjects` (trava), `quizzes` em andamento e `quiz_preparations` running (409), `answers` mais recente por questão da disciplina, `reports` | `quizzes` (kind retry, in_progress) e `quiz_questions` na mesma transação, sem preparação nem job (RF-38) |

## Tabelas citadas

`users`, `sessions`, `password_resets`, `login_attempts`, `subjects`, `documents`, `pages`, `quiz_preparations`, `quiz_preparation_documents`, `quizzes`, `quiz_questions`, `questions`, `options`, `answers`, `reports` e as tabelas do River (`river_job`). Mais os objetos no armazenamento de PDFs. É a lista que o ERD precisa cobrir.
