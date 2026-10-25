# Modelo de domínio

As entidades do IA Study, como se relacionam e as regras que nunca podem ser quebradas (invariantes). Os nomes seguem o glossário: o termo em português no texto, o identificador em inglês na coluna "Código" e, no diagrama, o mesmo identificador como nome de classe (`quiz_question` vira `QuizQuestion`).

Fontes: `docs/glossary.md`, `docs/user-stories.md`, `docs/requirements.md` e os ADRs em `docs/adr/`. Este documento não decide tabelas nem colunas; isso é o modelo de dados (`docs/data-model.md`), que parte daqui.

## Diagrama

```mermaid
classDiagram
    direction LR

    class User {
        email
    }
    class Session
    class PasswordReset {
        expires_at
        used_at
    }
    class Subject {
        name
    }
    class Document {
        name
        status
        rejection_reason
        page_count
    }
    class Page {
        number
        text
    }
    class QuizPreparation {
        requested_count
        status
    }
    class Quiz {
        kind
        status
        requested_count
    }
    class QuizQuestion {
        position
    }
    class Question {
        statement
        explanation
    }
    class Option {
        label
        text
        is_answer_key
    }
    class Answer {
        is_correct
        answered_at
    }
    class Report {
        reason
    }

    User "1" *-- "0..*" Session : sessões de login
    User "1" *-- "0..*" PasswordReset : links de recuperação
    User "1" *-- "0..*" Subject : disciplinas
    Subject "1" *-- "0..*" Document : PDFs
    Document "1" *-- "0..*" Page : páginas
    Subject "1" *-- "0..1" QuizPreparation : preparação
    QuizPreparation "0..*" --> "1..*" Document : PDFs escolhidos
    Subject "1" *-- "0..*" Quiz : sessões
    Quiz "1" *-- "1..*" QuizQuestion : questões, em ordem
    QuizQuestion "0..*" --> "1" Question : apresenta
    QuizQuestion "1" *-- "0..1" Answer : resposta
    Answer "0..*" --> "1" Option : alternativa escolhida
    Document "1" *-- "0..*" Question : gerada de
    Question "1" *-- "4" Option : alternativas
    Question "0..*" --> "1" Page : citação
    Question "1" *-- "0..1" Report : reporte
```

Losango cheio: a parte só existe com o todo e some com ele. Seta: referência, sem posse.

## Entidades

| Entidade | Código | O que é | Pertence a |
| -------- | ------ | ------- | ---------- |
| Aluno | `user` | A pessoa cadastrada; a conta é o seu e-mail e senha. | — |
| Sessão de login | `session` | O período autenticado entre o login e o logout. Expira sem uso (RNF-22). | Aluno |
| Link de recuperação de senha | `password_reset` | O link enviado por e-mail para redefinir a senha. Vale 1 hora e uma vez só (RNF-21). | Aluno |
| Disciplina | `subject` | O agrupador de uma matéria. | Aluno |
| PDF | `document` | Um PDF enviado para uma disciplina. O arquivo fica no armazenamento de objetos e o texto, nas páginas (ADR-0007). | Disciplina |
| Página | `page` | Uma página de um PDF, numerada a partir de 1, com o texto extraído. É o que a citação aponta. | PDF |
| Preparação | `quiz_preparation` | A geração das questões de uma sessão do tipo `new`, do pedido até a sessão existir ou falhar. Guarda os PDFs escolhidos e a quantidade pedida, para "Tentar de novo". | Disciplina |
| Sessão | `quiz` | Um conjunto ordenado de questões que o aluno responde, do tipo `new` ou `retry`. | Disciplina |
| Questão da sessão | `quiz_question` | Uma questão numa sessão, na sua posição. Uma questão pode aparecer em várias sessões: a do tipo `new` que a apresentou e as do tipo `retry` que a refazem. | Sessão |
| Questão | `question` | Uma questão de múltipla escolha gerada de um PDF: enunciado, alternativas, explicação e citação. | PDF |
| Alternativa | `option` | Um dos 4 itens entre os quais o aluno escolhe numa questão; exatamente uma alternativa é o gabarito. | Questão |
| Resposta | `answer` | A alternativa escolhida pelo aluno numa questão da sessão, com o acerto ou erro. | Questão da sessão |
| Reporte | `report` | O registro de que uma questão tem problema, com o motivo. | Questão |

**Gabarito** e **citação** não são entidades. O gabarito é a alternativa marcada como gabarito; a citação é a referência da questão a uma página, que já diz o PDF e o número da página.

## Estados

### Preparação

```mermaid
stateDiagram-v2
    [*] --> running : aluno confirma a nova sessão
    running --> [*] : questões geradas, a sessão nasce em andamento
    running --> failed : a geração falha
    running --> exhausted : nenhuma questão inédita
    failed --> running : tentar de novo
    failed --> [*] : aluno fecha o aviso
    exhausted --> [*] : aluno fecha o aviso ou escolhe uma saída
```

| Estado | Código | Significado |
| ------ | ------ | ----------- |
| Sendo preparada | `running` | As questões estão sendo geradas. Na tela: "preparando a sessão". |
| Falhou | `failed` | A geração falhou e nenhuma sessão foi criada (RF-24). O aviso fica na disciplina até o aluno fechar (RF-22). |
| Material esgotado | `exhausted` | O material não rendeu nenhuma questão inédita (RF-23). O aviso, com as três saídas, fica na disciplina até o aluno fechar. |

Quando a sessão nasce, a preparação deixa de existir. A preparação nunca aparece no histórico.

### PDF

```mermaid
stateDiagram-v2
    [*] --> processing : envio aceito
    processing --> ready : texto extraído de todas as páginas
    processing --> rejected : escaneado, corrompido, protegido, acima do limite de páginas ou falha no processamento
    rejected --> [*] : aluno fecha o aviso
    ready --> [*] : aluno apaga o PDF
    processing --> [*] : aluno apaga o PDF
```

| Estado | Código | Significado |
| ------ | ------ | ----------- |
| Processando | `processing` | O texto está sendo extraído, em segundo plano (ADR-0008). Ainda não tem páginas. |
| Pronto | `ready` | Tem todas as páginas com o texto e pode entrar numa sessão. |
| Recusado | `rejected` | Não pode ser usado. Guarda o motivo e fica na lista até o aluno fechar o aviso. |

### Sessão

```mermaid
stateDiagram-v2
    [*] --> in_progress : preparação conclui (new) ou aluno confirma refazer (retry)
    in_progress --> completed : não resta questão sem resposta (última respondida ou reportada)
    in_progress --> completed : aluno encerra com pelo menos uma resposta
    in_progress --> completed : PDF apagado e não resta questão sem resposta
    in_progress --> [*] : aluno encerra sem nenhuma resposta
    in_progress --> [*] : PDF apagado e não resta questão nenhuma
    completed --> [*] : PDF apagado e não resta questão respondida
```

| Estado | Código | Significado |
| ------ | ------ | ----------- |
| Em andamento | `in_progress` | Tem questões sem resposta e pode ser retomada. |
| Concluída | `completed` | Todas as questões não reportadas têm resposta, ou o aluno encerrou. Não muda mais, exceto quando um PDF é apagado. |

Uma sessão concluída nunca volta a em andamento.

## Invariantes

### Posse e isolamento

1. Tudo pertence a um aluno, por uma cadeia de posse única: disciplina → PDF → página e questão; disciplina → sessão → questão da sessão → resposta. Um aluno nunca lê nem altera nada fora da própria cadeia (RF-39).
2. Uma sessão só contém questões de PDFs da sua disciplina. Uma preparação só escolhe PDFs prontos da sua disciplina.

### Nomes

3. O nome de uma disciplina tem de 1 a 100 caracteres, sem ser só espaços, e é único entre as disciplinas do aluno, ignorando maiúsculas e acentos (US-06).
4. O nome de um PDF é único dentro da disciplina, com a mesma comparação do nome da disciplina, entre os PDFs processando ou prontos; um PDF recusado não ocupa o nome (US-10).

### Questão

5. Uma questão tem exatamente 4 alternativas, e exatamente uma é o gabarito (glossário).
6. A citação de uma questão aponta para uma página do PDF de onde a questão foi gerada.
7. Uma questão não muda depois de gerada: enunciado, alternativas, gabarito, explicação e citação ficam como nasceram.

### Sessão e preparação

8. Uma disciplina tem no máximo uma sessão em andamento **ou** uma preparação sendo preparada, nunca as duas e nunca duas de um tipo (RF-25). Uma preparação que falhou ou esgotou o material não bloqueia: só o aviso fica, e uma nova preparação o substitui.
9. Uma sessão nasce com todas as suas questões, de uma vez; não existe sessão parcialmente criada (RF-21, RF-24).
10. Uma sessão tem de 1 a 20 questões. A quantidade pedida é 5, 10 ou 20; a sessão pode ter menos que a pedida, nunca mais (RF-23, RF-38).
11. As posições das questões numa sessão começam em 1 e não têm buracos nem repetição. O aluno responde na ordem das posições (RF-26).
12. Uma sessão do tipo `new` só recebe questões inéditas. Uma sessão do tipo `retry` só recebe questões a refazer.
13. Uma questão sem resposta está em no máximo uma sessão em andamento.

### Resposta

14. Uma questão da sessão tem no máximo uma resposta, e a resposta não muda depois de gravada (RF-27).
15. A alternativa escolhida é uma das alternativas da questão. O acerto é a alternativa escolhida ser o gabarito, calculado na hora da resposta, sem IA (RF-28).
16. Só uma sessão em andamento recebe respostas.

### Reporte

17. Uma questão tem no máximo um reporte, que não pode ser desfeito (RF-33).
18. Uma questão reportada nunca mais entra numa sessão, e as respostas a ela não contam no histórico nem nos acertos (RF-36).

### PDF

19. Um PDF pronto tem exatamente `page_count` páginas, numeradas de 1 a `page_count`. Um PDF processando ou recusado não tem páginas nem questões.

## Conceitos derivados

Não são guardados: são calculados a partir das entidades, para não divergirem.

| Conceito | Como se calcula |
| -------- | --------------- |
| Questão inédita | Questão sem nenhuma resposta, sem reporte e fora de qualquer sessão em andamento. |
| Questão vista | Questão com pelo menos uma resposta. |
| Questão a refazer | Questão sem reporte cuja resposta mais recente, entre todas as sessões da disciplina, é um erro. |
| Histórico | As respostas do aluno a questões sem reporte. |
| Acertos de uma sessão | Respostas certas sobre respostas dadas, sem contar questões reportadas. |
| Material esgotado | Os PDFs escolhidos não têm questão inédita, e a geração não produz nenhuma nova. |
| Questões que faltam | Questões da sessão em andamento sem resposta e sem reporte. |

Encerrar uma sessão retira dela as questões sem resposta (RF-32). Por isso elas voltam sozinhas a ser inéditas (sessão `new`) ou continuam a refazer (sessão `retry`), sem nenhum campo a atualizar.

## Exclusões

Excluir alguma coisa apaga tudo o que pertence a ela, seguindo os losangos cheios do diagrama.

| Excluir | Apaga também | Efeito em outras sessões |
| ------- | ------------ | ------------------------ |
| Aluno (US-05) | Sessões de login, links de recuperação, disciplinas e tudo delas. | — |
| Disciplina (US-09) | PDFs, páginas, questões, alternativas, reportes, preparação, sessões, questões da sessão e respostas. | — |
| PDF (US-12) | Páginas, questões geradas dele, as alternativas, os reportes e as questões da sessão que as apresentam, com as respostas. | Cada sessão que tinha essas questões segue as transições "PDF apagado" do diagrama de estados da sessão. Uma preparação sendo preparada com esse PDF perde o PDF da escolha; sem nenhum PDF, falha. |
| Sessão (encerrar sem resposta, US-17; ou PDF apagado, US-12) | Questões da sessão. | As questões voltam a ser inéditas. |

Redefinir a senha (US-04) apaga todas as sessões de login do aluno e marca o link como usado.
