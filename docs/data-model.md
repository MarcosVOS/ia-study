# Modelo de dados

As tabelas do PostgreSQL (ADR-0001), com as chaves, as cardinalidades e onde cada invariante do modelo de domínio é garantida. Parte de `docs/domain-model.md` e cobre toda leitura e gravação de `docs/sequence-diagrams.md`. Muda no mesmo commit da migration que muda o esquema (ADR-0003).

O ERD mostra só as chaves. Todas as colunas, com tipo, nulabilidade, regra e origem, estão no [dicionário de dados](#dicionario), nesta mesma página.

## Convenções

- **Nomes:** a tabela é o identificador do glossário no plural (`quiz_question` → `quiz_questions`), e as colunas usam os nomes do modelo de domínio.
- **Ids:** toda tabela de entidade tem `id uuid`, UUIDv7 gerado no Go (ADR-0012). Só a tabela de ligação `quiz_preparation_documents` e a `login_attempts`, que não são entidades, fogem disso.
- **Posse:** toda chave estrangeira da cadeia de posse é `ON DELETE CASCADE`, seguindo os losangos cheios do modelo de domínio. As referências sem posse (setas no modelo de domínio) também apagam em cascata quando apagar o alvo apaga a dona, como se explica em cada tabela.
- **Datas:** `timestamptz`.
- **Fila:** as tabelas do River (`river_job` e as auxiliares) são criadas pela migration do próprio River (ADR-0009). Este documento as cita, mas não as redesenha. Os `args` do job `password_reset_request` guardam o e-mail em claro, também quando ele não tem conta; o job concluído fica 7 dias e depois é apagado (ADR-0008, regra 6).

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
        text name_key "UK com user_id"
    }
    documents {
        uuid id PK
        uuid subject_id FK
        text name_key "UK parcial com subject_id"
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
| `subjects` | Disciplina | `(user_id, name_key)` | `users` |
| `documents` | PDF | `(subject_id, name_key)`, só entre `processing` e `ready` | `subjects` |
| `pages` | Página | `(document_id, number)` | `documents` |
| `quiz_preparations` | Preparação | `subject_id`: no máximo uma por disciplina, em qualquer estado | `subjects` |
| `quiz_preparation_documents` | — (PDFs escolhidos na preparação) | `(quiz_preparation_id, document_id)` | `quiz_preparations` ou `documents` |
| `quizzes` | Sessão | `subject_id`, só entre `in_progress` | `subjects` |
| `quiz_questions` | Questão da sessão | `(quiz_id, position)` e `(quiz_id, question_id)` | `quizzes` ou `questions` |
| `questions` | Questão | — | `documents` |
| `options` | Alternativa | `(question_id, label)`; `question_id` só entre `is_answer_key` | `questions` |
| `answers` | Resposta | `quiz_question_id` | `quiz_questions` |
| `reports` | Reporte | `question_id` | `questions` |

`name_key` é o nome sem maiúsculas e sem acentos, calculado pelo banco com a extensão `unaccent` (ADR-0001). A mesma coluna serve à busca (RF-18).

`quiz_questions.question_id` e `answers.option_id` são referências sem posse no modelo de domínio, mas apagam em cascata: uma questão só some quando o seu PDF é apagado (US-12), e então as questões da sessão e as respostas a ela somem junto. Os ajustes da sessão que sobra (concluir, apagar, renumerar) são da transação de [Apagar PDF](sequence-diagrams.md#apagar-pdf-us-12), não do banco.

## Onde cada invariante é garantida

O banco garante tudo que uma chave, um índice ou um `CHECK` alcança. O resto fica numa transação descrita em `docs/sequence-diagrams.md`, e cada uma tem teste de integração (ADR-0017).

| Invariante | No banco | Na transação |
| ---------- | -------- | ------------ |
| 1. Posse e isolamento | Cascata na cadeia de posse | Toda rota lê o id junto com o dono (RF-39) |
| 2. Sessão e preparação só com PDFs da disciplina | — | Criar a preparação confere que os PDFs são prontos e da disciplina |
| 3. Nome da disciplina | `CHECK` de 1 a 100 caracteres e não só espaços; índice único em `name_key` | — |
| 4. Nome do PDF | Índice único parcial em `name_key` | — |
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
| Disciplinas (T-05) | `subjects (user_id, name_key, id)` |
| PDFs (T-06) | `documents (subject_id, name_key, id)` |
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

<a id="dicionario"></a>

## Dicionário de dados

Cada coluna com tipo, nulabilidade, regra e origem. "Origem" aponta para o que exige a coluna: story, requisito, ADR ou invariante do modelo de domínio (`inv.`).

Valem para todas as tabelas e não se repetem nelas:

- **`id uuid`**, não nulo, chave primária, UUIDv7 gerado no Go (ADR-0012).
- **Colunas de data** são `timestamptz`. As de criação (`created_at`, `answered_at`, `attempted_at`) têm `DEFAULT now()`.
- **Estados e motivos** são `text` com `CHECK` na lista de valores, e não um tipo `enum` do PostgreSQL. Acrescentar um valor depois é trocar o `CHECK` numa migration, o que um `enum` não permite dentro de uma transação.
- **Chaves estrangeiras** são `ON DELETE CASCADE` (ver [Tabelas](#tabelas)) e têm índice na coluna, porque toda cascata e toda leitura de posse passam por elas.
- **Hashes de segredos** (`token_hash`) são o SHA-256 do valor aleatório de 256 bits, em `bytea`. Um valor com essa entropia não precisa de hash lento; o Argon2id fica só para a senha (ADR-0006).

### users

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `email` | `text` | não | Gravado sem espaços nas pontas e em minúsculas. Único. O formato é validado pela API (`422`). | US-01, RF-02 |
| `password_hash` | `text` | não | Argon2id no formato PHC (`$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>`), com os parâmetros e o salt dentro, para trocar a configuração sem migrar as senhas antigas. A senha tem pelo menos 8 caracteres, conferidos antes do hash. | RNF-16, ADR-0006, US-01 |
| `created_at` | `timestamptz` | não | | |

### sessions

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `user_id` | `uuid` | não | FK `users`. | |
| `token_hash` | `bytea` | não | Hash do id que vai no cookie. Único. | ADR-0006 |
| `created_at` | `timestamptz` | não | | |
| `last_used_at` | `timestamptz` | não | Atualizada no máximo uma vez por hora. Sem uso há 30 dias, a sessão de login é recusada e apagada. Índice para a limpeza periódica. | RNF-22, ADR-0006 |

### password_resets

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `user_id` | `uuid` | não | FK `users`. Índice com `created_at`, para contar os pedidos da última hora. | RNF-20 |
| `token_hash` | `bytea` | sim | Nulo até o worker gerar o token e enviar o e-mail. Único quando não nulo. | ADR-0006, [Recuperar senha](sequence-diagrams.md#recuperar-senha-us-04) |
| `expires_at` | `timestamptz` | sim | Envio + 1 h. Nulo junto com `token_hash` (`CHECK`: os dois nulos ou os dois preenchidos). | RNF-21 |
| `used_at` | `timestamptz` | sim | Preenchida ao redefinir a senha. Um link usado não vale mais. | RNF-21, US-04 |
| `created_at` | `timestamptz` | não | Data do pedido. | RNF-20 |

### login_attempts

Não é entidade: é o contador do limite de tentativas. A chave é um `bigint` gerado pelo banco (`GENERATED ALWAYS AS IDENTITY`), já que nenhuma rota recebe esse id.

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `bigint` | não | Identidade do banco. | |
| `email` | `text` | não | Como `users.email`: sem espaços nas pontas e em minúsculas. Sem FK, porque o e-mail pode não ter conta. Índice com `attempted_at`. | RNF-19, ADR-0006 |
| `attempted_at` | `timestamptz` | não | Só as falhas são gravadas. | RNF-19 |

### subjects

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `user_id` | `uuid` | não | FK `users`. | inv. 1 |
| `name` | `text` | não | Gravado sem espaços nas pontas. `CHECK` de 1 a 100 caracteres. | US-06, inv. 3 |
| `name_key` | `text` | não | Coluna gerada pelo banco: `name` em minúsculas e sem acentos (`unaccent`, numa função marcada como imutável para poder ser indexada). Único com `user_id`. Usada na ordem da lista e na busca. | inv. 3, RF-18, RF-19 |
| `created_at` | `timestamptz` | não | | |

### documents

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | Também a chave do objeto no armazenamento de PDFs. | ADR-0007 |
| `subject_id` | `uuid` | não | FK `subjects`. | inv. 1 |
| `name` | `text` | não | O nome do arquivo enviado, sem espaços nas pontas. `CHECK` de 1 a 255 caracteres. | US-10 |
| `name_key` | `text` | não | Como `subjects.name_key`. Único com `subject_id` só entre `processing` e `ready`. | inv. 4, RF-18, RF-19 |
| `status` | `text` | não | `processing`, `ready` ou `rejected`. Nasce `processing`. | US-10, ADR-0008 |
| `rejection_reason` | `text` | sim | `scanned`, `corrupted`, `password_protected`, `too_many_pages` ou `processing_failed`. Preenchido só quando `status = rejected`. | US-10, RF-14 |
| `page_count` | `integer` | sim | De 1 a 300. Preenchido só quando `status = ready`. | RNF-07, inv. 19 |
| `created_at` | `timestamptz` | não | | |

Os motivos de recusa no envio (não é PDF, acima de 20 MB, nome repetido) nunca chegam a esta tabela: o envio é recusado antes de gravar.

### pages

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | ADR-0012 |
| `document_id` | `uuid` | não | FK `documents`. Único com `number`. | |
| `number` | `integer` | não | A partir de 1. | inv. 19 |
| `text` | `text` | não | O texto extraído da página. Pode ser vazio, numa página só com imagem dentro de um PDF com texto. | RF-13, ADR-0007 |

### quiz_preparations

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `subject_id` | `uuid` | não | FK `subjects`. Único: no máximo uma preparação por disciplina, em qualquer estado. | inv. 8 |
| `status` | `text` | não | `running`, `failed` ou `exhausted`. Nasce `running`. | RF-22, RF-23, RF-24 |
| `requested_count` | `smallint` | não | 5, 10 ou 20. Guardado para "Tentar de novo". | RF-20 |
| `created_at` | `timestamptz` | não | Início da preparação, para medir o RNF-03. | RNF-03 |

### quiz_preparation_documents

Chave primária composta pelas duas colunas.

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `quiz_preparation_id` | `uuid` | não | FK `quiz_preparations`. | |
| `document_id` | `uuid` | não | FK `documents`. Apagar o PDF tira-o da escolha. | US-12 |

### quizzes

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `subject_id` | `uuid` | não | FK `subjects`. Único entre as sessões `in_progress`. | inv. 8 |
| `kind` | `text` | não | `new` ou `retry`. | RF-20, RF-38 |
| `status` | `text` | não | `in_progress` ou `completed`. Nasce `in_progress`. | US-14, US-17 |
| `requested_count` | `smallint` | não | 5, 10 ou 20. Com menos `quiz_questions` que isso, T-08 avisa quantas a sessão tem. | RF-23, RF-38 |
| `created_at` | `timestamptz` | não | Data mostrada no histórico e ordem da lista. | RF-19, RF-34 |
| `completed_at` | `timestamptz` | sim | Preenchida só quando `status = completed`. | |
| `ai_model` | `text` | sim | O modelo que gerou as questões. Nulo em `retry` e numa `new` que não chamou o provedor. | ADR-0015 |
| `ai_input_tokens` | `integer` | sim | Nulo junto com `ai_model`. | ADR-0015, RNF-14 |
| `ai_output_tokens` | `integer` | sim | Nulo junto com `ai_model`. | ADR-0015, RNF-14 |
| `ai_cost_usd` | `numeric(10,6)` | sim | Custo da preparação em dólares, como o provedor cobra, calculado pelos tokens e pelo preço do modelo na hora. A conversão para reais do RNF-14 e do RNF-15 é feita no relatório. Nulo junto com `ai_model`. | ADR-0015, RNF-14, RNF-15 |

`CHECK`: as quatro colunas de IA são todas nulas ou todas preenchidas, e só uma sessão `new` as carrega. Ficam nulas numa `new` que nasceu só de questões inéditas que os PDFs escolhidos já tinham, porque essa preparação não chamou provedor nenhum e não custou nada (item 0017).

### quiz_questions

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | Único também com `question_id`, para a chave composta de `answers`. | inv. 15 |
| `quiz_id` | `uuid` | não | FK `quizzes`. | |
| `question_id` | `uuid` | não | FK `questions`. Único com `quiz_id`: uma questão aparece uma vez por sessão. | |
| `position` | `smallint` | não | De 1 a 20. Único com `quiz_id`, verificado só no fim da transação (`DEFERRABLE INITIALLY DEFERRED`), para permitir renumerar. | inv. 10, inv. 11, RF-26 |

### questions

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `document_id` | `uuid` | não | FK `documents`: o PDF de onde a questão foi gerada. | inv. 1 |
| `statement` | `text` | não | O enunciado. Não muda depois de gravado. | RF-21, inv. 7 |
| `explanation` | `text` | não | Mostrada no erro. Não muda depois de gravada. | US-15, inv. 7 |
| `cited_page_number` | `integer` | não | A página citada. FK com `document_id` para `pages (document_id, number)`. | US-15, inv. 6 |
| `created_at` | `timestamptz` | não | | |

### options

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | Único também com `question_id`, para a chave composta de `answers`. | inv. 15 |
| `question_id` | `uuid` | não | FK `questions`. | |
| `label` | `text` | não | `A`, `B`, `C` ou `D`. Único com `question_id`, o que limita a questão a 4 alternativas. | inv. 5 |
| `text` | `text` | não | O texto da alternativa. | RF-21 |
| `is_answer_key` | `boolean` | não | Verdadeiro só no gabarito. Índice único parcial em `question_id` onde é verdadeiro: no máximo um gabarito por questão. | inv. 5, RF-28 |

### answers

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `quiz_question_id` | `uuid` | não | Único: uma resposta por questão da sessão. FK com `question_id` para `quiz_questions (id, question_id)`. | inv. 14, RF-27 |
| `question_id` | `uuid` | não | A questão respondida, repetida para as chaves compostas e para a consulta de questões a refazer. Índice com `answered_at`. | inv. 15, RF-37 |
| `option_id` | `uuid` | não | A alternativa escolhida. FK com `question_id` para `options (question_id, id)`. | inv. 15 |
| `is_correct` | `boolean` | não | `options.is_answer_key` da alternativa escolhida, calculado ao gravar, sem IA. Não muda. | RF-28, inv. 14 |
| `answered_at` | `timestamptz` | não | O momento da confirmação. Define qual é a resposta mais recente de uma questão. | RF-27, RF-37 |

### reports

| Coluna | Tipo | Nulo | Regra | Origem |
| ------ | ---- | ---- | ----- | ------ |
| `id` | `uuid` | não | | |
| `question_id` | `uuid` | não | FK `questions`. Único: um reporte por questão. | inv. 17 |
| `reason` | `text` | não | `wrong_answer_key`, `out_of_material` ou `confusing`. | RF-33 |
| `created_at` | `timestamptz` | não | Para medir o sinal precoce do PRD. | PRD (Sucesso) |
