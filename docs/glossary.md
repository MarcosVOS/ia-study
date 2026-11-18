# Glossário

Linguagem ubíqua do IA Study. Cada conceito tem **um só nome** em português (interface e documentos) e um só identificador em inglês (código, tabelas, rotas). Os termos da coluna "Não usar" são proibidos para o conceito da linha.

Fonte: `docs/prd.md`. O glossário cresce junto com as user stories, o modelo de domínio e o modelo de dados; um termo novo entra aqui antes de entrar no código.

## Pessoas e acesso

| Termo | Código | Definição | Não usar |
| ----- | ------ | --------- | -------- |
| **Aluno** | `user` | Pessoa cadastrada que estuda na plataforma. Acessa apenas os próprios dados. | usuário, estudante, cliente |
| **Conta** | `user` | O cadastro do aluno: e-mail e senha. Não é uma entidade à parte; aparece nas ações _criar conta_ e _excluir conta_. Excluir a conta apaga todos os dados do aluno. | perfil, cadastro (como entidade) |
| **Sessão de login** | `session` | Período autenticado do aluno, entre o login e o logout. Só existe no código e nos documentos técnicos. | sessão (sozinha) |
| **Link de recuperação de senha** | `password_reset` | Link enviado por e-mail para o aluno redefinir a senha. Vale por tempo limitado e uma vez só. | token, código de recuperação |
| **Canal de eventos** | `events` | Conexão que cada aba aberta do aluno mantém para saber o que muda em segundo plano (um PDF que sai de _processando_, uma preparação que termina). Só existe no código e nos documentos técnicos (ADR-0018). | notificação, push, websocket |
| **Evento** | `document.updated` | Um aviso do canal: diz o que mudou, com o id e o estado novo, e nada mais. Não é a fonte de verdade — a tela relê o estado pela rota de sempre. | mensagem, push |

## Disciplina e material

| Termo | Código | Definição | Não usar |
| ----- | ------ | --------- | -------- |
| **Disciplina** | `subject` | Agrupador criado pelo aluno para uma matéria (ex.: _Gestão e Qualidade de Software_). Contém PDFs e sessões. | matéria, curso, cadeira |
| **PDF** | `document` | Um arquivo enviado pelo aluno para uma disciplina. Precisa ter texto selecionável. | arquivo, documento, material (para um arquivo só) |
| **Processando** / **Pronto** / **Recusado** | `document.status` = `processing` / `ready` / `rejected` | Estados de um PDF depois do envio. _Processando_: o texto está sendo extraído. _Pronto_: pode entrar numa sessão. _Recusado_: não pode ser usado; fica na lista com o motivo até o aluno fechar o aviso. | válido/inválido, pendente |
| **PDF escaneado** | — | PDF só com imagem, sem texto selecionável. É recusado no processamento com uma mensagem clara. | PDF inválido |
| **Material** | — | O conjunto de PDFs de uma disciplina, ou os PDFs escolhidos para uma sessão. Não é entidade nem tabela. | conteúdo, apostila |
| **Página** | `page` | Uma página de um PDF, numerada a partir de 1. Um slide exportado em PDF é uma página. | slide, folha |

## Prática

| Termo | Código | Definição | Não usar |
| ----- | ------ | --------- | -------- |
| **Sessão** | `quiz` | Conjunto de 5, 10 ou 20 questões (padrão 10) que o aluno responde sobre o material de uma disciplina. No código é sempre `quiz`; "sessão" sozinha não aparece no código. | sessão de login, simulado, prova, teste, rodada |
| **Tipo de sessão** | `quiz.kind` | `new`: questões inéditas sobre todos ou alguns PDFs da disciplina. `retry`: as questões a refazer da disciplina. | modo |
| **Em andamento** | `in_progress` | Estado da sessão que ainda tem questões sem resposta. Pode ser retomada de onde parou. Cada disciplina tem no máximo uma. | aberta, pausada, incompleta |
| **Preparação** | `quiz_preparation` | A geração das questões de uma sessão do tipo `new`, do pedido até a sessão existir. Estados: _sendo preparada_ (`running`), _falhou_ (`failed`) e _material esgotado_ (`exhausted`). Não é uma sessão e não aparece no histórico. | geração (como entidade), job |
| **Concluída** | `completed` | Estado da sessão em que todas as questões não reportadas têm resposta, ou que o aluno encerrou. | finalizada, fechada, encerrada (como estado) |
| **Encerrar** | — | Ação do aluno que leva uma sessão em andamento a concluída antes do fim. As questões sem resposta voltam a ser inéditas; uma sessão sem nenhuma resposta é apagada. | cancelar, abandonar, desistir |
| **Questão** | `question` | Pergunta de múltipla escolha gerada a partir de um PDF, com 4 alternativas, um gabarito, uma explicação e uma citação. Uma questão sem resposta pertence à sessão que a apresentou e só aparece nela, até a sessão ser encerrada. | pergunta, exercício, item |
| **Questão da sessão** | `quiz_question` | Uma questão numa sessão, com a sua posição. A mesma questão pode estar em várias sessões: a do tipo `new` que a apresentou e as do tipo `retry` que a refazem. | item da sessão |
| **Alternativa** | `option` | Uma das opções de resposta de uma questão. | opção, escolha, resposta (para a opção) |
| **Gabarito** | — | A alternativa correta de uma questão. A correção compara a resposta com o gabarito e não depende da IA. | resposta certa, chave |
| **Resposta** | `answer` | A alternativa que o aluno escolheu numa questão. É gravada no momento em que é dada. Resulta em acerto ou erro. | tentativa |
| **Acerto** / **Erro** | `answer.is_correct` | Resultado de uma resposta: igual ao gabarito (acerto) ou diferente (erro). | certo/errado como substantivo, falha |
| **Explicação** | `explanation` | Texto mostrado depois de um erro, baseado no material, que justifica o gabarito. Sempre traz uma citação. | justificativa, feedback, comentário |
| **Citação** | `citation` | Referência ao PDF e à página de onde vem a explicação, para o aluno conferir com o que o professor ensinou. | fonte, referência |
| **Questão inédita** | — | Questão que o aluno ainda não respondeu. Toda sessão do tipo `new` traz só questões inéditas. | questão nova |
| **Questão vista** | — | Questão que o aluno já respondeu. Só volta por meio de uma sessão do tipo `retry`. Apenas apresentada, sem resposta, ainda não conta como vista. | questão usada, questão respondida |
| **Material esgotado** | — | O material escolhido não rende mais questões inéditas. Uma sessão nova vem com as que restam; sem nenhuma, não é criada, e o aluno é levado a refazer as que errei, escolher outros PDFs ou enviar mais material. | — |

## Histórico e revisão

| Termo | Código | Definição | Não usar |
| ----- | ------ | --------- | -------- |
| **Histórico** | — | O conjunto das respostas do aluno, em todas as sessões. Não é tabela à parte: são as respostas. Respostas a questões reportadas não contam. | log, registro, desempenho |
| **Refazer as que errei** | `quiz.kind = retry` | Ação que cria uma sessão do tipo `retry` com as questões a refazer de uma disciplina. | revisar, revisão (reservado à revisão adaptativa, fora do MVP) |
| **Questão a refazer** | — | Questão cuja última resposta do aluno foi um erro, considerando todas as sessões da disciplina. Deixa de ser questão a refazer quando o aluno acerta. | questão errada, pendente |

## Qualidade das questões

| Termo | Código | Definição | Não usar |
| ----- | ------ | --------- | -------- |
| **Reporte** | `report` | Registro do aluno de que uma questão tem problema, com um motivo. Uma questão reportada nunca mais aparece, e a resposta a ela não conta no histórico. | denúncia, reclamação, flag |
| **Motivo do reporte** | `report.reason` | `wrong_answer_key` (_gabarito errado_), `out_of_material` (_fora do material_) ou `confusing` (_confusa_). | categoria, tipo |

## Conceitos de produto

Termos usados no PRD para descrever o problema. Não viram entidade nem código.

- **Lacuna**: parte do material que o aluno acha que entendeu e não entendeu. Uma questão errada revela uma lacuna.
- **Ilusão de competência**: a sensação de conhecer o conteúdo só porque ele parece familiar depois de reler.
