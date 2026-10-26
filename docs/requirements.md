# Requisitos

Fontes: `docs/prd.md`, `docs/user-stories.md`, `docs/wireframes.md` e `docs/glossary.md`. Os termos seguem o glossário.

## Funcionais

Cada requisito funcional (RF) diz uma capacidade do sistema e aponta para as stories que a originam. As regras detalhadas (limites, mensagens, casos não felizes) ficam nos critérios de aceite das stories, que são a fonte de verdade; o RF não as repete. Um RF sem story é escopo inventado.

"Convenções" refere-se à seção de mesmo nome em `docs/user-stories.md`, que vale para todas as stories.

### Contas

| RF | O sistema deve | Stories |
| -- | -------------- | ------- |
| RF-01 | Criar a conta do aluno com e-mail e senha, sem verificar o e-mail, e já deixá-lo logado. | US-01 |
| RF-02 | Recusar a criação de conta com e-mail já cadastrado, oferecendo a recuperação de senha. | US-01 |
| RF-03 | Autenticar o aluno por e-mail e senha, sem revelar qual dos dois está errado. | US-02 |
| RF-04 | Encerrar a sessão de login no logout. | US-03 |
| RF-05 | Exigir login em todas as telas, exceto criar conta, login e recuperar senha, e devolver o aluno à tela que tentou abrir. | US-02, US-03, Convenções |
| RF-06 | Enviar por e-mail um link de redefinição de senha, de uso único e com validade, respondendo do mesmo jeito exista a conta ou não. | US-04 |
| RF-07 | Redefinir a senha por um link válido e encerrar todas as sessões de login do aluno. | US-04 |
| RF-08 | Excluir a conta mediante a senha, apagando todos os dados do aluno e liberando o e-mail para uma conta nova. | US-05 |

### Disciplinas

| RF | O sistema deve | Stories |
| -- | -------------- | ------- |
| RF-09 | Criar uma disciplina com nome único entre as disciplinas do aluno. | US-06 |
| RF-10 | Listar as disciplinas do aluno com o número de PDFs prontos de cada uma e a indicação de sessão em andamento. | US-07 |
| RF-11 | Renomear uma disciplina com as mesmas regras de nome da criação. | US-08 |
| RF-12 | Apagar uma disciplina e tudo dela, informando antes quantos PDFs e sessões vão sumir. | US-09 |

### PDFs

| RF | O sistema deve | Stories |
| -- | -------------- | ------- |
| RF-13 | Receber um PDF numa disciplina, processá-lo em segundo plano (extrair o texto de cada página) e deixá-lo disponível para sessões quando fica pronto. | US-10, US-13 |
| RF-14 | Recusar, com o motivo: no envio, arquivo que não é PDF, acima do limite de tamanho ou com nome repetido na disciplina; no processamento, PDF escaneado, corrompido, protegido por senha, acima do limite de páginas ou que não pôde ser processado, mantendo-o na lista como recusado até o aluno fechar o aviso. | US-10 |
| RF-15 | Não guardar nada de um envio interrompido. | US-10 |
| RF-16 | Listar os PDFs de uma disciplina com nome e número de páginas. | US-11 |
| RF-17 | Apagar um PDF com as questões geradas dele, as respostas e os reportes delas, e ajustar a sessão em andamento que tinha essas questões. | US-12 |

### Listas

| RF | O sistema deve | Stories |
| -- | -------------- | ------- |
| RF-18 | Buscar por nome nas listas de disciplinas e de PDFs, ignorando maiúsculas e acentos, aceitando parte do nome e exigindo todas as palavras em qualquer ordem. | US-07, US-11, Convenções |
| RF-19 | Ordenar disciplinas e PDFs em ordem alfabética e sessões da mais recente para a mais antiga. | US-07, US-11, US-19, Convenções |

### Sessão de questões

| RF | O sistema deve | Stories |
| -- | -------------- | ------- |
| RF-20 | Criar uma sessão do tipo `new` sobre os PDFs escolhidos da disciplina, com 5, 10 ou 20 questões (padrão: todos os PDFs e 10). | US-13 |
| RF-21 | Gerar, a partir dos PDFs escolhidos, questões inéditas de múltipla escolha, cada uma com alternativas, gabarito, explicação e citação (PDF e página). | US-13, US-15 |
| RF-22 | Preparar a sessão em segundo plano: a preparação continua se o aluno sai da tela, e a disciplina mostra que a sessão está sendo preparada e, se terminar sem sessão, o resultado até o aluno fechar o aviso. | US-13 |
| RF-23 | Tratar o material esgotado: criar a sessão com as questões inéditas que restam e avisar quantas são, ou, sem nenhuma, não criar a sessão e oferecer refazer as que errei, escolher outros PDFs ou enviar mais material. | US-13 |
| RF-24 | Não criar a sessão quando a geração falha, permitindo tentar de novo. | US-13 |
| RF-25 | Manter no máximo uma sessão em andamento ou sendo preparada por disciplina, de qualquer tipo, exigindo retomar ou encerrar a atual antes de criar outra. | US-13, US-20 |
| RF-26 | Apresentar as questões uma por vez, na ordem da sessão, sem pular. | US-14 |
| RF-27 | Gravar a resposta no momento da confirmação, sem permitir trocá-la depois. | US-14 |
| RF-28 | Corrigir a resposta comparando-a com o gabarito, sem depender da IA. | US-14 |
| RF-29 | Mostrar, num erro, o gabarito, a explicação e a citação; num acerto, só que o aluno acertou. | US-14, US-15 |
| RF-30 | Concluir a sessão quando não resta questão sem resposta e mostrar o resultado: acertos sobre questões respondidas e, se houve erro, o atalho para refazer as que errei. | US-14, US-18 |
| RF-31 | Retomar uma sessão em andamento na primeira questão sem resposta, mostrando antes quantas faltam. | US-16 |
| RF-32 | Encerrar uma sessão em andamento: ela passa a concluída e as questões sem resposta voltam a ser inéditas; sem nenhuma resposta, a sessão é apagada. | US-17 |
| RF-33 | Registrar o reporte de uma questão com um motivo (`wrong_answer_key`, `out_of_material` ou `confusing`), sem desfazer: a questão nunca mais aparece, a resposta a ela não conta no histórico e a sessão segue. | US-18 |

### Histórico e refazer

| RF | O sistema deve | Stories |
| -- | -------------- | ------- |
| RF-34 | Listar as sessões de uma disciplina com data, tipo, estado e acertos sobre questões respondidas. | US-19 |
| RF-35 | Mostrar o detalhe de uma sessão: cada questão respondida com a resposta do aluno, o gabarito, a explicação e a citação. | US-19 |
| RF-36 | Excluir do histórico e dos acertos as questões reportadas e as respostas a elas. | US-18, US-19 |
| RF-37 | Calcular as questões a refazer de uma disciplina (última resposta foi um erro, em todas as sessões) e mostrar quantas são. | US-20 |
| RF-38 | Criar na hora, sem preparação, uma sessão do tipo `retry` com 5, 10 ou 20 questões a refazer (padrão 10), ou com as que existem se forem menos; sem nenhuma, a ação fica indisponível. | US-20 |

### Acesso e confirmação

| RF | O sistema deve | Stories |
| -- | -------------- | ------- |
| RF-39 | Dar a cada aluno acesso só aos próprios dados; uma disciplina, PDF ou sessão de outro aluno responde como não encontrada. | US-06 a US-20, Convenções |
| RF-40 | Pedir confirmação antes de apagar (conta, disciplina, PDF), encerrar uma sessão ou reportar uma questão; cancelar não muda nada. | US-05, US-09, US-12, US-17, US-18, Convenções |

Guardar a senha com hash, do básico de segurança do PRD, é requisito não funcional.

### Cobertura

Toda story do MVP tem pelo menos um RF.

| Story | RFs |
| ----- | --- |
| US-01 Criar conta | RF-01, RF-02 |
| US-02 Fazer login | RF-03, RF-05 |
| US-03 Fazer logout | RF-04, RF-05 |
| US-04 Recuperar senha | RF-06, RF-07 |
| US-05 Excluir conta | RF-08, RF-40 |
| US-06 Criar disciplina | RF-09, RF-39 |
| US-07 Listar e buscar disciplinas | RF-10, RF-18, RF-19, RF-39 |
| US-08 Renomear disciplina | RF-11, RF-39 |
| US-09 Apagar disciplina | RF-12, RF-39, RF-40 |
| US-10 Enviar PDF | RF-13, RF-14, RF-15, RF-39 |
| US-11 Listar e buscar PDFs | RF-16, RF-18, RF-19, RF-39 |
| US-12 Apagar PDF | RF-17, RF-39, RF-40 |
| US-13 Criar sessão | RF-20 a RF-25, RF-39 |
| US-14 Responder questão | RF-26 a RF-30, RF-39 |
| US-15 Ver explicação | RF-21, RF-29, RF-39 |
| US-16 Retomar sessão | RF-31, RF-39 |
| US-17 Encerrar sessão | RF-32, RF-39, RF-40 |
| US-18 Reportar questão | RF-30, RF-33, RF-36, RF-39, RF-40 |
| US-19 Ver histórico | RF-19, RF-34, RF-35, RF-36, RF-39 |
| US-20 Refazer as que errei | RF-25, RF-37, RF-38, RF-39 |

## Não funcionais

Cada requisito não funcional (RNF) tem um número e diz de onde vem: uma story, o PRD ou uma decisão tomada ao escrever este documento ("decisão"). Os números de desempenho e disponibilidade são medidos em produção, depois do deploy (fase 4 do roadmap); durante a construção, servem de alvo para os testes de carga no ambiente DEV.

"p95" quer dizer que 95% das medições ficam abaixo do valor. O tempo é medido no servidor, do recebimento do pedido ao envio da resposta, salvo quando a linha diz outra coisa.

### Desempenho

| RNF | Requisito | Número | Origem |
| --- | --------- | ------ | ------ |
| RNF-01 | Abrir uma tela: as leituras que preenchem T-05, T-06, T-07, T-11, T-12 e T-13. | p95 ≤ 500 ms | decisão |
| RNF-02 | Gravar uma resposta e devolver a correção, com explicação e citação no erro. | p95 ≤ 300 ms | US-14, US-15 |
| RNF-03 | Preparar uma sessão do tipo `new`, da confirmação à primeira questão. | p95 ≤ 30 s (5 questões), 60 s (10), 120 s (20) | US-13, decisão |
| RNF-04 | Criar uma sessão do tipo `retry`, que não tem preparação. | p95 ≤ 1 s | US-20 |
| RNF-05 | Processar um PDF: do fim do envio até ele ficar pronto ou recusado, incluindo a espera na fila, sem contar o tempo de transferência. | p95 ≤ 10 s para um PDF no limite do RNF-07 | US-10 |
| RNF-06 | Os alvos RNF-01 a RNF-05 valem com a carga do RNF-09. | 50 alunos simultâneos | decisão |

### Volume

| RNF | Requisito | Número | Origem |
| --- | --------- | ------ | ------ |
| RNF-07 | Limite de um PDF no envio. Acima de qualquer um dos dois, o PDF é recusado com o motivo (RF-14). | ≤ 20 MB e ≤ 300 páginas | US-10, decisão |
| RNF-08 | Contas que o MVP comporta sem mudar a arquitetura. | 1.000 alunos | decisão |
| RNF-09 | Alunos usando o produto ao mesmo tempo, com qualquer número deles preparando sessões. | 50 simultâneos | decisão |
| RNF-10 | Armazenamento de PDFs dimensionado para o RNF-08, estimando 10 PDFs de 5 MB por aluno. | 50 GB | decisão (estimativa) |

### Disponibilidade e recuperação

| RNF | Requisito | Número | Origem |
| --- | --------- | ------ | ------ |
| RNF-11 | Disponibilidade mensal em produção. | ≥ 99,5% (até ~3,6 h fora do ar por mês) | decisão |
| RNF-12 | Taxa de falha da geração: preparações que terminam em erro (RF-24), sem contar material esgotado. | ≤ 5% por semana | decisão |
| RNF-13 | Backup do banco e dos PDFs. Uma resposta confirmada só se perde num desastre, e no máximo o último dia. | Diário, guardado por 7 dias; perda máxima (RPO) 24 h; restauração (RTO) ≤ 4 h | decisão |

### Custo

| RNF | Requisito | Número | Origem |
| --- | --------- | ------ | ------ |
| RNF-14 | Custo de IA para preparar uma sessão do tipo `new`, proporcional à quantidade de questões. | ≤ R$ 0,25 (5 questões), R$ 0,50 (10), R$ 1,00 (20) | decisão |
| RNF-15 | Custo total de IA por mês durante o piloto. O teto depois do lançamento é decidido na revisão da métrica de produto, quatro semanas após o lançamento. | ≤ R$ 50/mês | PRD (Sucesso), decisão |

Uma sessão do tipo `retry` não gera questões e não tem custo de IA.

### Segurança básica

LGPD completa fica fora do MVP (não-objetivo do PRD). Entra só o básico de segurança do PRD.

| RNF | Requisito | Número | Origem |
| --- | --------- | ------ | ------ |
| RNF-16 | Senha guardada só como hash, com algoritmo adaptativo e salt por senha; Argon2id, escolhido no ADR-0006. | 0 senhas em texto puro, inclusive em logs | PRD |
| RNF-17 | Tráfego em produção só por HTTPS. | 100% das requisições | decisão |
| RNF-18 | Isolamento entre alunos (RF-39) coberto por teste automatizado: cada rota que recebe o id de uma disciplina, PDF, sessão ou questão tem um teste com o id de outro aluno, que espera "não encontrado". | 100% dessas rotas | PRD, Convenções |
| RNF-19 | Limite de tentativas de login por e-mail. Acima dele, o login responde "muitas tentativas, tente de novo em 15 minutos", exista a conta ou não. | 5 falhas em 15 min → bloqueio de 15 min | decisão |
| RNF-20 | Limite de pedidos de recuperação de senha por e-mail. Acima dele, a resposta continua a mesma (US-04), mas nenhum e-mail é enviado. | 3 pedidos por hora | US-04, decisão |
| RNF-21 | Validade do link de recuperação de senha, de uso único. | 1 h | US-04 |
| RNF-22 | Sessão de login sem uso expira e leva ao login. | 30 dias sem uso | decisão |
| RNF-23 | Exclusão de conta, disciplina ou PDF: os dados somem do banco na hora, e os PDFs somem do armazenamento logo depois, por um job com novas tentativas (ADR-0007); nos backups, somem quando o backup expira. | Banco na hora; armazenamento logo depois; backups em até 7 dias (RNF-13) | US-05, US-09, US-12 |
| RNF-24 | Segredos (chaves de API, senha do banco) fora do repositório, lidos do ambiente. | 0 segredos versionados | decisão |

### Compatibilidade

| RNF | Requisito | Número | Origem |
| --- | --------- | ------ | ------ |
| RNF-25 | Navegadores suportados. | Últimas 2 versões de Chrome, Edge, Firefox e Safari | PRD (plataforma web), decisão |
| RNF-26 | Largura de tela: todas as telas dos wireframes são usáveis sem rolagem horizontal. | A partir de 360 px | decisão |
| RNF-27 | Limite de envios de erros do front-end (`POST /api/client_errors`) por IP. Acima dele, a rota responde `429` com `Retry-After`. | 20 por minuto, rajada de 20 | ADR-0015, decisão |
