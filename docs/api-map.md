# Inventário de endpoints

O mapa tela → API: para cada tela e modal de `docs/wireframes.md`, o que dispara cada chamada, o que ela envia e o que recebe. É o planejamento do contrato: o `openapi.yaml` é escrito a partir daqui e prevalece quando os dois divergem (ADR-0002, ADR-0010).

Fontes: `docs/wireframes.md`, `docs/user-stories.md`, `docs/sequence-diagrams.md`, `docs/data-model.md` e os ADRs 0002, 0006, 0010, 0013, 0014 e 0018.

## Convenções

- **Prefixo** `/api`. Os health checks (ADR-0015) ficam numa porta interna e não fazem parte da API.
- **Nomes:** o segmento da rota é o identificador do glossário no plural, como as tabelas (`/api/quiz_questions`). `sessions` são as sessões de login e `quizzes` as sessões, como no glossário.
- **Coleção dentro da dona, item pela raiz:** listar e criar ficam sob a dona (`/api/subjects/{subject_id}/documents`), e ler, alterar e apagar um item vão direto ao id (`/api/documents/{document_id}`). A posse é conferida no item de qualquer jeito (RF-39).
- **Autenticação:** toda rota exige a sessão de login (cookie, ADR-0006), exceto as marcadas com **pública**. Sem ela: `401 unauthenticated`, e o front-end leva ao login (RF-05).
- **Dono:** toda rota com id de disciplina, PDF, sessão ou questão da sessão responde `404 not_found` para o id de outro aluno, igual a um id inexistente (RF-39). Cada uma tem o teste do RNF-18.
- **Erros:** Problem Details com `code` (ADR-0013). A coluna "Recebe" lista só os `code` próprios da rota. `401 unauthenticated`, `404 not_found`, `400` de requisição malformada e `500` valem para todas e não são repetidos.
- **Listas:** paginadas por cursor, com `limit` e `cursor` e resposta `{ items, next_cursor }` (ADR-0014). Marcadas com "lista paginada".
- **Corpo:** JSON, exceto o envio de PDF (`multipart/form-data`). Como o contrato é OpenAPI 3.0 (ADR-0010), nenhum `DELETE` tem corpo.
- Os tipos da coluna "Recebe" (`Subject`, `Quiz`…) estão em [Recursos](#recursos).

## Contas

| Tela | Gatilho | Método | Rota | Envia | Recebe | Story |
| ---- | ------- | ------ | ---- | ----- | ------ | ----- |
| T-01 | "Criar conta" | `POST` | `/api/users` (pública) | `{ email, password }` | `201 User` + cookie. `422` com `errors` (e-mail inválido, senha curta). `409 email_taken` | US-01 |
| T-02 | "Entrar" | `POST` | `/api/sessions` (pública) | `{ email, password }` | `201 User` + cookie. `401 invalid_credentials`. `429 too_many_attempts` com `Retry-After` | US-02 |
| Cabeçalho, T-13 | "Sair" | `DELETE` | `/api/sessions/current` | — | `204`, apaga o cookie. Também sem sessão de login válida | US-03 |
| T-03 | "Enviar link" | `POST` | `/api/password_resets` (pública) | `{ email }` | `202`, sempre. `422` só para e-mail em formato inválido | US-04 |
| T-04 | Abrir a tela pelo link | `POST` | `/api/password_resets/verification` (pública) | `{ token }` | `204`. `404 password_reset_invalid` (expirado, usado ou inexistente) | US-04 |
| T-04 | "Salvar e entrar" | `POST` | `/api/password_resets/redemption` (pública) | `{ token, password }` | `201 User` + cookie da sessão de login nova. `404 password_reset_invalid`. `422` (senha curta) | US-04 |
| T-13; front-end ao iniciar | Abrir a tela | `GET` | `/api/users/me` | — | `200 User`. O `401` diz ao front-end que não há login | US-05, RF-05 |
| M-08 | "Excluir conta" | `POST` | `/api/users/me/deletion` | `{ password }` | `204`, apaga o cookie. `422` com `errors: [{ field: password, code: invalid_password }]` | US-05 |

O token de recuperação vai no corpo, e não na rota: a rota aparece nos logs e nos traces, e o ADR-0015 proíbe token neles. Por isso conferir o link é um `POST`, mesmo sem gravar nada.

A senha errada na exclusão é `422` e não `401`: o `401` leva o front-end ao login (ADR-0013), e aqui o aluno continua logado com um erro no campo (M-08).

## Disciplinas

| Tela | Gatilho | Método | Rota | Envia | Recebe | Story |
| ---- | ------- | ------ | ---- | ----- | ------ | ----- |
| T-05 | Abrir, buscar, rolar até o fim | `GET` | `/api/subjects?q=&cursor=&limit=` | — | `200` lista paginada de `SubjectSummary`, ordem por nome. Sem resultado: `items: []` | US-07 |
| M-01 em T-05 | "Salvar" | `POST` | `/api/subjects` | `{ name }` | `201 Subject`. `422` (vazio, só espaços, mais de 100). `409 subject_name_taken` | US-06 |
| T-06, T-07, T-08, T-10, M-02, M-04, M-07 | Abrir; evento `document.updated` ou `quiz_preparation.updated`; depois de cada ação na disciplina | `GET` | `/api/subjects/{subject_id}` | — | `200 Subject` | US-08 a US-13, US-16, US-20 |
| M-01 em T-06 | "Salvar" | `PATCH` | `/api/subjects/{subject_id}` | `{ name }` | `200 Subject`. `422`. `409 subject_name_taken` | US-08 |
| M-02 | "Apagar disciplina" | `DELETE` | `/api/subjects/{subject_id}` | — | `204` | US-09 |

`GET /api/subjects/{subject_id}` é a rota da disciplina para todas as telas que mostram alguma parte dela: o nome, as contagens de M-02, o bloco da sessão em andamento ou da preparação (T-06, M-04, T-08), a quantidade de questões a refazer (T-06, M-07) e a escolha da preparação que falhou ("Tentar de novo"). Os eventos do [canal](#canal-de-eventos) só dizem que algo mudou; a tela relê esta rota.

## PDFs

| Tela | Gatilho | Método | Rota | Envia | Recebe | Story |
| ---- | ------- | ------ | ---- | ----- | ------ | ----- |
| T-06, T-07 | Abrir, buscar, rolar até o fim | `GET` | `/api/subjects/{subject_id}/documents?q=&cursor=&limit=` | — | `200` lista paginada de `Document`, em todos os estados, ordem por nome. T-07 carrega todas as páginas e mostra só os prontos; se não houver pronto, um `processing` na lista dá o aviso "espere o processamento terminar" | US-11, US-13 |
| T-06 | "Enviar PDFs" (um envio por arquivo) | `POST` | `/api/subjects/{subject_id}/documents` | `multipart/form-data`: `file` | `201 Document` (`processing`). `415 not_a_pdf`. `413 file_too_large`. `409 document_name_taken`. O progresso do envio é do navegador | US-10 |
| T-06 | Evento `document.updated` | `GET` | `/api/documents/{document_id}` | — | `200 Document`, pronto ou recusado. `404` se foi apagado | US-10 |
| M-03; "Fechar" de um recusado em T-06 | "Apagar PDF"; "Fechar" | `DELETE` | `/api/documents/{document_id}` | — | `204`. A tela relê a disciplina, cujo bloco da sessão pode ter mudado | US-10, US-12 |

O nome do PDF é o nome do arquivo enviado (`docs/data-model.md`); o envio não tem campo de nome.

## Sessão de questões

| Tela | Gatilho | Método | Rota | Envia | Recebe | Story |
| ---- | ------- | ------ | ---- | ----- | ------ | ----- |
| T-07; "Tentar de novo" em T-08 e T-06 | "Criar sessão"; "Tentar de novo" | `POST` | `/api/subjects/{subject_id}/quiz_preparations` | `{ document_ids, requested_count }` | `202 QuizPreparation` (`running`). `409 quiz_in_progress` ou `409 quiz_preparation_running` (abre M-04). `422` (PDF não pronto ou de fora da disciplina, lista vazia, quantidade fora de 5, 10 e 20) | US-13 |
| T-08, T-06 | Evento `quiz_preparation.updated` | `GET` | `/api/subjects/{subject_id}` | — | `200 Subject`. Com `quiz_in_progress`: a sessão nasceu, vai para T-09. Com `quiz_preparation.status` `failed` ou `exhausted`: o aviso | US-13 |
| T-08, T-06 | "Fechar" o aviso | `DELETE` | `/api/quiz_preparations/{quiz_preparation_id}` | — | `204`. `409 quiz_preparation_running` | US-13 |
| M-07 | "Começar" | `POST` | `/api/subjects/{subject_id}/quizzes` | `{ kind: "retry", requested_count }` | `201 Quiz`. `409 quiz_in_progress` ou `409 quiz_preparation_running`. `409 no_questions_to_retry`. `422` | US-20 |
| T-09, T-10, T-12; "Retomar" em T-06, M-04, T-11 | Abrir | `GET` | `/api/quizzes/{quiz_id}` | — | `200 Quiz`, com todas as questões (até 20, sem paginação, ADR-0014) | US-14, US-16, US-19 |
| T-09 | "Confirmar" | `POST` | `/api/quiz_questions/{quiz_question_id}/answer` | `{ option_id }` | `201 AnswerResult`. `409 quiz_not_in_progress`. `409 answer_exists`. `409 question_out_of_order`. `422` com `invalid_option` em `errors` | US-14, US-15 |
| M-06 | "Reportar e pular" | `POST` | `/api/quiz_questions/{quiz_question_id}/report` | `{ reason }` | `201 { quiz_status }`. `409 quiz_not_in_progress`. `409 report_exists`. `422` (motivo fora da lista) | US-18 |
| M-05 | "Encerrar sessão" | `PATCH` | `/api/quizzes/{quiz_id}` | `{ status: "completed" }` | `204`, também quando a sessão sem resposta é apagada. `409 quiz_not_in_progress` | US-17 |

Uma sessão do tipo `new` nunca é criada por `POST /api/subjects/{subject_id}/quizzes`: ela nasce da preparação, no worker. A rota só aceita `kind: "retry"`, e o campo existe para o contrato dizer isso.

T-09 abre na primeira questão de `Quiz.questions` sem `answer` e sem `reported`. "Questão 3 de 10" é a posição entre as não reportadas. "Próxima" usa a resposta de "Confirmar" e não relê a sessão; "Ver resultado" (T-10) relê.

## Histórico

| Tela | Gatilho | Método | Rota | Envia | Recebe | Story |
| ---- | ------- | ------ | ---- | ----- | ------ | ----- |
| T-11 | Abrir, rolar até o fim | `GET` | `/api/subjects/{subject_id}/quizzes?cursor=&limit=` | — | `200` lista paginada de `QuizSummary`, da mais recente para a mais antiga. Sem sessões: `items: []` | US-19 |
| T-12 | Abrir uma sessão | `GET` | `/api/quizzes/{quiz_id}` | — | `200 Quiz`. A tela mostra só as questões com `answer` e sem `reported` | US-19 |

## Canal de eventos

| Tela | Gatilho | Método | Rota | Envia | Recebe | Story |
| ---- | ------- | ------ | ---- | ----- | ------ | ----- |
| Qualquer tela depois do login | Abrir a aba | `GET` | `/api/events` | — | `200 text/event-stream`. Eventos `document.updated` e `quiz_preparation.updated` com `{ id, subject_id, status }`. Comentário de manutenção a cada 25 s | US-10, US-13 |
| Qualquer tela | Erro de JavaScript não tratado | `POST` | `/api/client_errors` (pública, limitada por IP) | `{ message, stack, url, request_id }` | `204`. `429` acima do limite | ADR-0015 |

O evento leva o `subject_id` para a tela saber se o aviso é da disciplina aberta, sem uma leitura a mais (ADR-0018).

## Recursos

Os campos de cada tipo, como o contrato vai declará-los. Datas em ISO 8601, ids em UUID (ADR-0012).

| Tipo | Campos |
| ---- | ------ |
| `User` | `id`, `email` |
| `SubjectSummary` | `id`, `name`, `ready_document_count`, `has_quiz_in_progress` (verdadeiro também com preparação `running`) |
| `Subject` | `id`, `name`, `document_count`, `quiz_count` (para M-02), `retry_question_count`, `quiz_in_progress` (`{ id, kind, question_count, answered_count, remaining_count }` ou nulo; os números servem a T-06 e M-05, e só `question_count` conta as questões reportadas), `quiz_preparation` (`QuizPreparation` ou nulo) |
| `Document` | `id`, `name`, `status` (`processing`, `ready`, `rejected`), `rejection_reason` (nulo ou `scanned`, `corrupted`, `password_protected`, `too_many_pages`, `processing_failed`), `page_count` (nulo fora de `ready`), `created_at` |
| `QuizPreparation` | `id`, `status` (`running`, `failed`, `exhausted`), `requested_count`, `document_ids` |
| `QuizSummary` | `id`, `kind` (`new`, `retry`), `status` (`in_progress`, `completed`), `created_at`, `answered_count` e `correct_count` (os dois sem as reportadas, RF-36) |
| `Quiz` | Os campos de `QuizSummary` e `subject` (`{ id, name }`), `requested_count`, `questions` (lista de `QuizQuestion`, por posição) |
| `QuizQuestion` | `id` (da questão da sessão), `position`, `statement`, `options` (`[{ id, label, text }]`), `reported`, `answer` (nulo ou `Answer`) |
| `Answer` | `option_id`, `is_correct`, `answer_key_option_id`, `explanation`, `citation` (`{ document_name, page_number }`) |
| `AnswerResult` | Os campos de `Answer` e `quiz_status`, para T-09 saber se a sessão concluiu. Na resposta de "Confirmar", `explanation` e `citation` vêm só no erro (RF-29); no `Quiz`, vêm em toda questão respondida, porque T-12 mostra a explicação também nos acertos |

**O gabarito, a explicação e a citação só saem numa questão já respondida.** `Quiz` nunca traz `is_answer_key` nas alternativas, nem a explicação de uma questão sem `answer`: quem lê a resposta da API antes de responder não descobre o gabarito.

A sessão com menos questões que as pedidas (o aviso de T-08) é `questions.length` menor que `requested_count`.

## Estados das telas

Cada estado não feliz dos wireframes e a resposta que o sinaliza.

| Tela | Estado | Resposta |
| ---- | ------ | -------- |
| T-01 | E-mail inválido, senha curta; e-mail em uso | `422` com `errors`; `409 email_taken` |
| T-02 | Credenciais erradas; muitas tentativas | `401 invalid_credentials`; `429 too_many_attempts` |
| T-03 | E-mail inválido | `422` com `errors` |
| T-04 | Link não vale mais; senha curta | `404 password_reset_invalid`; `422` |
| T-05, T-06, T-11 | Lista vazia; busca sem resultado | `200` com `items: []`; a tela diferencia pelo `q` enviado |
| T-06 a T-12 | Não encontrado, inclusive de outro aluno | `404 not_found` |
| T-06 | Sem sessão nem preparação; sem questões a refazer | `Subject.quiz_in_progress` e `Subject.quiz_preparation` nulos; `retry_question_count: 0` |
| T-06 | Preparação terminou sem sessão | `Subject.quiz_preparation.status` `failed` ou `exhausted` |
| T-06 | PDF recusado no envio; no processamento | `415`, `413`, `409 document_name_taken`; `Document.status: rejected` com `rejection_reason` |
| T-06 | Envio interrompido | Sem resposta: o navegador acusa a falha, e nada foi gravado (RF-15) |
| T-07 | Sem PDF pronto; com PDF processando | Lista de `Document` sem `ready`; com algum `processing` |
| T-07, M-07 | Sessão em andamento ou sendo preparada (M-04) | `409 quiz_in_progress` ou `409 quiz_preparation_running`; antes disso, `Subject` já mostra uma das duas e a tela abre M-04 sem chamar a rota |
| T-08 | Material esgotado; falha na geração | `quiz_preparation.status` `exhausted`; `failed` |
| T-08 | Menos questões que as pedidas | `Quiz.questions.length` < `Quiz.requested_count` |
| T-09 | Falha ao gravar a resposta | `500` ou rede: "Tentar de novo" reenvia; se a primeira tinha gravado, a segunda recebe `409 answer_exists` e a tela relê a sessão |
| M-08 | Senha errada | `422` com `invalid_password` |
| Qualquer tela | Falha ao carregar | `500` ou rede |

## Códigos de erro

Os `code` que esta API usa, para o enum do contrato (ADR-0013).

| `code` | Status | Rotas |
| ------ | ------ | ----- |
| `unauthenticated` | 401 | Todas as não públicas |
| `invalid_credentials` | 401 | Login |
| `cross_origin_request` | 403 | Todo `POST`, `PATCH` e `DELETE` vindo de outra origem, públicas incluídas |
| `not_found` | 404 | Todas com id |
| `password_reset_invalid` | 404 | Conferir link, redefinir senha |
| `email_taken` | 409 | Criar conta |
| `subject_name_taken` | 409 | Criar e renomear disciplina |
| `document_name_taken` | 409 | Enviar PDF |
| `quiz_in_progress` | 409 | Criar preparação, criar sessão `retry` |
| `quiz_preparation_running` | 409 | Criar preparação, criar sessão `retry`, fechar aviso |
| `no_questions_to_retry` | 409 | Criar sessão `retry` |
| `quiz_not_in_progress` | 409 | Responder, reportar, encerrar |
| `answer_exists` | 409 | Responder |
| `question_out_of_order` | 409 | Responder |
| `report_exists` | 409 | Reportar |
| `file_too_large` | 413 | Enviar PDF |
| `not_a_pdf` | 415 | Enviar PDF |
| `validation_failed` | 422 | Todas com corpo; detalhes em `errors` (`required`, `invalid_format`, `too_short`, `too_long`, `invalid_password`, `invalid_option`) |
| `too_many_attempts` | 429 | Login, erros do front-end |
| `invalid_cursor` | 400 | Listas paginadas |
| `malformed_request` | 400 | Todas com corpo: JSON inválido ou de tipo diferente do contrato |
| `internal_error` | 500 | Todas |

## Cobertura

Toda tela e modal dos wireframes tem pelo menos uma linha: T-01 a T-13 e M-01 a M-08. M-04 não chama nenhuma rota própria: lê o `Subject` que T-06 já tem e leva a T-09 ou a M-05. M-05 usa os números de `Subject.quiz_in_progress` (em T-06) ou de `Quiz` (em T-09) para o texto.

Toda story do MVP aparece na coluna "Story": US-01 a US-20.
