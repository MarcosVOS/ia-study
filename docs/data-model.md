# Modelo de dados

As tabelas do PostgreSQL (ADR-0001), com as chaves, as cardinalidades e onde cada invariante do modelo de domínio é garantida. Parte de `docs/domain-model.md` e cobre toda leitura e gravação de `docs/sequence-diagrams.md`. Muda no mesmo commit da migration que muda o esquema (ADR-0003).

O ERD mostra só as chaves. Todas as colunas, com tipo, nulabilidade, regra e origem, vão para o dicionário de dados, nesta mesma página (próximo item de `docs/to-do.md`).

## Convenções

- **Nomes:** a tabela é o identificador do glossário no plural (`quiz_question` → `quiz_questions`), e as colunas usam os nomes do modelo de domínio.
- **Ids:** toda tabela de entidade tem `id uuid`, UUIDv7 gerado no Go (ADR-0012). Só a tabela de ligação `quiz_preparation_documents` e a `login_attempts`, que não são entidades, fogem disso.
- **Posse:** toda chave estrangeira da cadeia de posse é `ON DELETE CASCADE`, seguindo os losangos cheios do modelo de domínio. As referências sem posse (setas no modelo de domínio) também apagam em cascata quando apagar o alvo apaga a dona, como se explica em cada tabela.
- **Datas:** `timestamptz`.
- **Fila:** as tabelas do River (`river_job` e as auxiliares) são criadas pela migration do próprio River (ADR-0009). Este documento as cita, mas não as redesenha.

## ERD

```mermaid
erDiagram
    users ||--o{ sessions : "sessões de login"
    users ||--o{ password_resets : "links de recuperação"
    users ||--o{ subjects : disciplinas
    subjects ||--o{ documents : PDFs
    documents ||--o{ pages : páginas
    subjects ||--o| quiz_preparations : preparação
    quiz_preparations ||--|{ quiz_preparation_documents : "PDFs escolhidos"
    documents ||--o{ quiz_preparation_documents : "escolhido em"
    subjects ||--o{ quizzes : sessões
    quizzes ||--|{ quiz_questions : "questões, em ordem"
    questions ||--o{ quiz_questions : "apresentada em"
    quiz_questions ||--o| answers : resposta
    options ||--o{ answers : "alternativa escolhida"
    documents ||--o{ questions : "gerada de"
    pages ||--o{ questions : citação
    questions ||--|{ options : "4 alternativas"
    questions ||--o| reports : reporte

    users {
        uuid id PK
        text email UK
    }
    sessions {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK
    }
    password_resets {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK "nulo até o worker enviar"
    }
    login_attempts {
        text email "sem FK: a conta pode não existir"
    }
    subjects {
        uuid id PK
        uuid user_id FK
        text name "UK com user_id, normalizado"
    }
    documents {
        uuid id PK
        uuid subject_id FK
        text name "UK parcial com subject_id, normalizado"
    }
    pages {
        uuid id PK
        uuid document_id FK "UK com number"
        int number
    }
    quiz_preparations {
        uuid id PK
        uuid subject_id FK,UK
    }
    quiz_preparation_documents {
        uuid quiz_preparation_id PK,FK
        uuid document_id PK,FK
    }
    quizzes {
        uuid id PK
        uuid subject_id FK "UK parcial: um in_progress"
    }
    quiz_questions {
        uuid id PK
        uuid quiz_id FK "UK com position e com question_id"
        uuid question_id FK
        int position
    }
    questions {
        uuid id PK
        uuid document_id FK
        int cited_page_number "FK com document_id para pages"
    }
    options {
        uuid id PK
        uuid question_id FK "UK com label"
    }
    answers {
        uuid id PK
        uuid quiz_question_id FK,UK
        uuid question_id "FK com quiz_question_id e com option_id"
        uuid option_id FK
    }
    reports {
        uuid id PK
        uuid question_id FK,UK
    }
```

O Mermaid desenha uma relação de cada vez. Duas chaves compostas garantem invariantes que o desenho não mostra:

- `questions (document_id, cited_page_number)` → `pages (document_id, number)`: a citação aponta para uma página **do mesmo PDF** de onde a questão foi gerada (invariante 6).
- `answers (quiz_question_id, question_id)` → `quiz_questions (id, question_id)` e `answers (question_id, option_id)` → `options (question_id, id)`: a alternativa escolhida é **da questão respondida** (invariante 15). O `question_id` repetido em `answers` existe para isso, e também serve à consulta de questões a refazer, que agrupa as respostas por questão.

## Tabelas

| Tabela | Entidade | Unicidade | Apagada junto com |
| ------ | -------- | --------- | ----------------- |
| `users` | Aluno | `email` (minúsculo) | — |
| `sessions` | Sessão de login | `token_hash` | `users` |
| `password_resets` | Link de recuperação de senha | `token_hash`, quando não nulo | `users` |
| `login_attempts` | — (contador do RNF-19, ADR-0006) | — | Nada em cascata. Excluir a conta apaga as linhas do e-mail; a limpeza periódica, as com mais de 15 min. |
| `subjects` | Disciplina | `(user_id, nome normalizado)` | `users` |
| `documents` | PDF | `(subject_id, nome normalizado)`, só entre `processing` e `ready` | `subjects` |
| `pages` | Página | `(document_id, number)` | `documents` |
| `quiz_preparations` | Preparação | `subject_id`: no máximo uma por disciplina, em qualquer estado | `subjects` |
| `quiz_preparation_documents` | — (PDFs escolhidos na preparação) | `(quiz_preparation_id, document_id)` | `quiz_preparations` ou `documents` |
| `quizzes` | Sessão | `subject_id`, só entre `in_progress` | `subjects` |
| `quiz_questions` | Questão da sessão | `(quiz_id, position)` e `(quiz_id, question_id)` | `quizzes` ou `questions` |
| `questions` | Questão | — | `documents` |
| `options` | Alternativa | `(question_id, label)`; `question_id` só entre `is_answer_key` | `questions` |
| `answers` | Resposta | `quiz_question_id` | `quiz_questions` |
| `reports` | Reporte | `question_id` | `questions` |

"Nome normalizado" é o nome sem maiúsculas e sem acentos, com a extensão `unaccent` (ADR-0001). A mesma normalização serve à busca (RF-18).

`quiz_questions.question_id` e `answers.option_id` são referências sem posse no modelo de domínio, mas apagam em cascata: uma questão só some quando o seu PDF é apagado (US-12), e então as questões da sessão e as respostas a ela somem junto. Os ajustes da sessão que sobra (concluir, apagar, renumerar) são da transação de [Apagar PDF](sequence-diagrams.md#apagar-pdf-us-12), não do banco.

## Onde cada invariante é garantida

O banco garante tudo que uma chave, um índice ou um `CHECK` alcança. O resto fica numa transação descrita em `docs/sequence-diagrams.md`, e cada uma tem teste de integração (ADR-0017).

| Invariante | No banco | Na transação |
| ---------- | -------- | ------------ |
| 1. Posse e isolamento | Cascata na cadeia de posse | Toda rota lê o id junto com o dono (RF-39) |
| 2. Sessão e preparação só com PDFs da disciplina | — | Criar a preparação confere que os PDFs são prontos e da disciplina |
| 3. Nome da disciplina | `CHECK` de 1 a 100 caracteres e não só espaços; índice único normalizado | — |
| 4. Nome do PDF | Índice único parcial normalizado | — |
| 5. 4 alternativas, um gabarito | `label` entre A e D, único por questão (no máximo 4); no máximo um gabarito por questão | O worker só grava a questão com 4 alternativas e um gabarito |
| 6. Citação no mesmo PDF | Chave composta `questions` → `pages` | — |
| 7. Questão não muda | — | Nenhuma rota altera `questions` ou `options` |
| 8. Uma sessão em andamento **ou** uma preparação sendo preparada | Índice único parcial em `quizzes`; único em `quiz_preparations.subject_id` | O "ou" atravessa duas tabelas, e nenhum índice o alcança: criar sessão e criar preparação travam a linha de `subjects` antes de conferir as duas |
| 9. Sessão nasce inteira | — | `quizzes` e `quiz_questions` na mesma transação |
| 10. De 1 a 20 questões | `CHECK` de `requested_count` em 5, 10 ou 20; `position` entre 1 e 20 | Sessão vazia não é criada |
| 11. Posições sem buracos | Índice único `(quiz_id, position)`, verificado só no fim da transação, para permitir renumerar | Apagar PDF renumera |
| 12. `new` só com inéditas, `retry` só com a refazer | — | A preparação e o refazer leem só essas |
| 13. Questão sem resposta em uma sessão em andamento | — | Decorre da invariante 8: a questão é de uma disciplina, que tem uma sessão em andamento só |
| 14. Uma resposta por questão da sessão | Índice único em `answers.quiz_question_id` | — |
| 15. Alternativa da questão; acerto pelo gabarito | Chaves compostas em `answers` | `is_correct` calculado ao gravar |
| 16. Só sessão em andamento recebe resposta | — | Responder trava a sessão e confere o estado |
| 17. Um reporte por questão | Índice único em `reports.question_id` | — |
| 18. Reportada não volta | — | A preparação e o refazer excluem questões com reporte |
| 19. Páginas de 1 a `page_count` | `number` ≥ 1 | O worker grava as páginas e o `page_count` na mesma transação |

## Índices das listas

Cada lista paginada tem um índice com a chave de ordenação e o id como desempate (ADR-0014):

| Lista | Índice |
| ----- | ------ |
| Disciplinas (T-05) | `subjects (user_id, nome normalizado, id)` |
| PDFs (T-06) | `documents (subject_id, nome normalizado, id)` |
| Histórico (T-11) | `quizzes (subject_id, created_at desc, id desc)` |

Os demais índices (sessões de login por hash, tentativas por e-mail e data, respostas por questão) seguem as consultas dos diagramas de sequência e entram no dicionário.

## Tabelas esquecidas

| Tabela | No MVP? | Por quê |
| ------ | ------- | ------- |
| Sessões de login | Sim: `sessions` | ADR-0006 |
| Refresh tokens | Não | Sessão no servidor, sem JWT (ADR-0006) |
| Links de recuperação de senha | Sim: `password_resets` | US-04, ADR-0006 |
| Verificação de e-mail | Não | A conta é criada sem verificar o e-mail (US-01) |
| Papéis e permissões | Não | Um papel só, o aluno, que acessa os próprios dados (RF-39) |
| Arquivos | Sim: `documents`, com o objeto no armazenamento de PDFs | ADR-0007 |
| Notificações | Não | Não-objetivo do PRD. Os avisos de PDF recusado e de preparação são o estado de `documents` e `quiz_preparations`, e não uma tabela de notificações |
| Log de auditoria | Não | Fora do MVP. O que precisa ficar registrado já é dado de domínio (`reports`, `answers`), e o resto vai para os logs (ADR-0015) |
| Configurações do usuário | Não | Nenhuma story tem preferência do aluno |
| Tentativas de login | Sim: `login_attempts` | RNF-19, ADR-0006 |
| Fila | Sim: tabelas do River | ADR-0008, ADR-0009 |

## Cobertura dos diagramas de sequência

Toda tabela lida ou gravada em `docs/sequence-diagrams.md` está no ERD: `users`, `sessions`, `password_resets`, `login_attempts`, `subjects`, `documents`, `pages`, `quiz_preparations`, `quiz_preparation_documents`, `quizzes`, `quiz_questions`, `questions`, `options`, `answers`, `reports` e `river_job`. Nenhuma tabela do ERD fica fora dos diagramas.

O custo de IA fica em `quizzes`, na sessão que a preparação gerou (ADR-0015). O de uma preparação que falhou não é gravado no banco e aparece só nas métricas, até o ADR do provedor de IA decidir outra coisa.
