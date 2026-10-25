# Casos de uso e user stories

Cada funcionalidade abre com um caso de uso enxuto: os passos na ordem, cada um apontando para a story que define suas regras. As regras ficam só nos critérios de aceite das stories, nunca no caso de uso.

Fontes: `docs/prd.md` e `docs/glossary.md`. Os termos seguem o glossário.

## Convenções

Valem para todas as stories e não são repetidas nelas.

- **Sem login.** Qualquer tela, exceto criar conta, login e recuperar senha, leva ao login. Depois do login, o aluno volta à tela que tentou abrir.
- **Dados de outro aluno.** Uma disciplina, PDF ou sessão de outro aluno responde como inexistente ("não encontrado"), sem revelar que existe.
- **Ações destrutivas.** Apagar e encerrar pedem confirmação antes. Cancelar não muda nada.
- **Busca.** Segue a regra do PRD: ignora maiúsculas e acentos, encontra parte do nome e exige todas as palavras, em qualquer ordem. Sem resultado, a lista diz que nada foi encontrado para o termo buscado.
- **Ordem das listas.** Disciplinas e PDFs em ordem alfabética; sessões da mais recente para a mais antiga.

## Contas

**Caso de uso:** o aluno cria uma conta, entra e sai, recupera a senha esquecida e pode excluir a conta.

1. Aluno cria a conta com e-mail e senha → US-01
2. Aluno faz login → US-02
3. Aluno faz logout → US-03
4. Aluno esqueceu a senha e a redefine por e-mail → US-04
5. Aluno exclui a conta → US-05

### US-01 Criar conta

Como aluno, quero criar uma conta com e-mail e senha, para guardar minhas disciplinas e meu histórico.

**Critérios de aceite:**

- Dado um e-mail não cadastrado e uma senha com pelo menos 8 caracteres, quando crio a conta, então entro direto, sem verificar o e-mail.
- Dado um e-mail já cadastrado, quando tento criar a conta, então vejo que o e-mail já está em uso e um atalho para recuperar a senha.
- Dado um e-mail em formato inválido ou uma senha com menos de 8 caracteres, quando tento criar a conta, então vejo o erro no campo correspondente e nada é criado.

### US-02 Fazer login

Como aluno, quero entrar com e-mail e senha, para acessar meus dados.

**Critérios de aceite:**

- Dado e-mail e senha corretos, quando faço login, então entro na lista de disciplinas.
- Dado um e-mail não cadastrado ou uma senha errada, quando faço login, então vejo "e-mail ou senha inválidos", sem dizer qual dos dois.
- Dado que errei o login muitas vezes seguidas com o mesmo e-mail (limite nos requisitos não funcionais), quando tento de novo, então vejo "muitas tentativas, tente de novo em 15 minutos", exista a conta ou não.

### US-03 Fazer logout

Como aluno, quero sair da conta, para que outra pessoa no mesmo computador não acesse meus dados.

**Critérios de aceite:**

- Dado que estou logado, quando faço logout, então minha sessão de login termina e volto ao login.
- Dado que fiz logout, quando volto a uma tela anterior pelo navegador, então sou levado ao login.

### US-04 Recuperar senha

Como aluno, quero redefinir minha senha pelo e-mail, para voltar a acessar a conta quando a esqueço.

**Critérios de aceite:**

- Dado qualquer e-mail, quando peço a recuperação, então vejo a mesma mensagem ("se o e-mail estiver cadastrado, enviamos um link"), exista a conta ou não.
- Dado um e-mail cadastrado, quando peço a recuperação, então recebo um link válido por 1 hora e de uso único.
- Dado um link válido, quando defino uma senha nova com pelo menos 8 caracteres, então a senha muda, todas as minhas sessões de login terminam e entro com a senha nova.
- Dado um link expirado ou já usado, quando o abro, então vejo que ele não vale mais e um atalho para pedir outro.

### US-05 Excluir conta

Como aluno, quero excluir minha conta, para que meus dados deixem de existir.

**Critérios de aceite:**

- Dado que confirmo a exclusão digitando minha senha, quando excluo a conta, então todos os meus dados são apagados (disciplinas, PDFs, questões, sessões, respostas e reportes) e volto ao login.
- Dado uma senha errada na confirmação, quando tento excluir, então nada é apagado.
- Dado que excluí a conta, quando tento fazer login com o mesmo e-mail, então vejo "e-mail ou senha inválidos", e o e-mail pode ser usado numa conta nova.

## Disciplinas

**Caso de uso:** o aluno organiza o estudo em disciplinas.

1. Aluno cria uma disciplina → US-06
2. Aluno vê e busca suas disciplinas → US-07
3. Aluno corrige o nome de uma disciplina → US-08
4. Aluno apaga uma disciplina → US-09

### US-06 Criar disciplina

Como aluno, quero criar uma disciplina, para separar o material de cada matéria.

**Critérios de aceite:**

- Dado um nome com 1 a 100 caracteres, quando crio a disciplina, então ela aparece na lista, sem PDFs.
- Dado um nome igual ao de outra disciplina minha (ignorando maiúsculas e acentos), quando tento criar, então vejo que o nome já existe e nada é criado.
- Dado um nome vazio ou só com espaços, quando tento criar, então vejo o erro no campo.

### US-07 Listar e buscar disciplinas

Como aluno, quero ver e buscar minhas disciplinas, para chegar rápido à que vou estudar.

**Critérios de aceite:**

- Dado que tenho disciplinas, quando abro a lista, então vejo todas, cada uma com quantos PDFs prontos tem e se há uma sessão em andamento.
- Dado que não tenho nenhuma disciplina, quando abro a lista, então vejo um convite para criar a primeira.
- Dado um termo de busca, quando busco, então a lista mostra só as disciplinas que atendem à regra de busca.

### US-08 Renomear disciplina

Como aluno, quero corrigir o nome de uma disciplina, para não ter que apagá-la e perder o histórico.

**Critérios de aceite:**

- Dado um nome novo válido, quando renomeio, então a disciplina passa a ter esse nome e nada mais muda.
- Dado um nome novo igual ao de outra disciplina minha, ou inválido, então valem as mesmas recusas da US-06.

### US-09 Apagar disciplina

Como aluno, quero apagar uma disciplina, para tirar da lista o que não estudo mais.

**Critérios de aceite:**

- Dado que peço para apagar, então a confirmação diz quantos PDFs e sessões vão sumir.
- Dado que confirmo, então somem a disciplina e tudo dela: PDFs, questões, sessões, respostas e reportes.

## PDFs

**Caso de uso:** o aluno monta o material de uma disciplina.

1. Aluno envia um PDF para a disciplina → US-10
2. Aluno vê e busca os PDFs da disciplina → US-11
3. Aluno apaga um PDF → US-12

### US-10 Enviar PDF

Como aluno, quero enviar os PDFs da disciplina, para praticar com questões tiradas deles.

**Critérios de aceite:**

- Dado um PDF dentro do limite de tamanho (definido nos requisitos não funcionais), quando envio, então ele aparece na lista da disciplina como "processando" e, em alguns segundos, fica pronto, com o número de páginas, e já pode ser usado numa sessão.
- Dado um arquivo que não é PDF, ou um PDF acima do limite de tamanho, quando envio, então ele é recusado na hora com o motivo.
- Dado um PDF escaneado, quando ele é processado, então fica na lista como recusado, com a mensagem de que só PDFs com texto selecionável são aceitos.
- Dado um PDF corrompido, protegido por senha, acima do limite de páginas, ou que não pôde ser processado, quando ele é processado, então fica na lista como recusado, com o motivo.
- Dado um PDF recusado na lista, quando fecho o aviso, então ele some da lista. Um PDF recusado não conta como nome repetido, e posso enviar outro com o mesmo nome.
- Dado um PDF com o mesmo nome de outro da disciplina (ignorando maiúsculas e acentos), quando envio, então ele é recusado e vejo que já existe um PDF com esse nome.
- Dado que o envio falha no meio (conexão caiu), então nada fica na lista e posso enviar de novo.

### US-11 Listar e buscar PDFs

Como aluno, quero ver e buscar os PDFs de uma disciplina, para saber que material já enviei.

**Critérios de aceite:**

- Dado uma disciplina com PDFs, quando abro a disciplina, então vejo os PDFs com nome e número de páginas.
- Dado uma disciplina sem PDFs, quando abro, então vejo um convite para enviar o primeiro.
- Dado um termo de busca, quando busco, então a lista mostra só os PDFs que atendem à regra de busca.

### US-12 Apagar PDF

Como aluno, quero apagar um PDF, para tirar da disciplina um material errado ou que não uso mais.

**Critérios de aceite:**

- Dado que confirmo, então somem o PDF, as questões geradas a partir dele, as respostas a elas e os reportes delas; essas respostas saem do histórico.
- Dado uma sessão em andamento com questões desse PDF, então essas questões saem da sessão. Se não sobra questão sem resposta, a sessão passa a concluída; se não sobra questão nenhuma, a sessão é apagada.
- Dado uma sessão concluída cujas questões respondidas eram todas desse PDF, então a sessão é apagada e sai do histórico.
- Dado uma sessão sendo preparada com esse PDF entre os escolhidos, então a preparação segue sem ele; se não sobra PDF escolhido, a preparação falha como na US-13.

## Sessão de questões

**Caso de uso:** o aluno pratica com questões inéditas sobre o material de uma disciplina.

1. Aluno escolhe PDFs e quantidade, e o sistema prepara a sessão → US-13
2. Aluno responde uma questão por vez → US-14
3. No erro, aluno vê a explicação com a citação → US-15
4. Ao responder a última questão, aluno vê o resultado → US-14

Desvios:

- O material não rende questões suficientes ou esgotou → US-13
- Já existe uma sessão em andamento na disciplina → US-13
- Aluno sai no meio e volta depois → US-16
- Aluno desiste da sessão → US-17
- Aluno acha uma questão com problema → US-18

### US-13 Criar sessão

Como aluno, quero escolher os PDFs e a quantidade de questões, para praticar o material que preciso revisar.

**Critérios de aceite:**

- Dado uma disciplina com PDFs, quando abro "Nova sessão", então todos os PDFs vêm selecionados e a quantidade vem em 10; posso escolher alguns PDFs e 5, 10 ou 20.
- Dado que confirmo, então vejo "preparando a sessão" enquanto as questões são geradas e, ao terminar, a primeira questão. Todas as questões são inéditas.
- Dado que saio da tela durante a preparação, então a preparação continua, e a sessão aparece em andamento na disciplina quando fica pronta.
- Dado uma sessão sendo preparada, quando abro a disciplina, então vejo que a sessão está sendo preparada, e "Nova sessão" e "Refazer as que errei" se comportam como com uma sessão em andamento.
- Dado que a preparação termina sem sessão (falha na geração ou nenhuma questão inédita) depois que saí da tela, quando abro a disciplina, então vejo o resultado com as mesmas saídas da tela de preparação, até fechar o aviso.
- Dado que o material rende menos questões inéditas que as pedidas, então a sessão vem com as que restam e avisa quantas são.
- Dado que o material não rende nenhuma questão inédita, então a sessão não é criada e vejo três saídas: refazer as que errei, escolher outros PDFs ou enviar mais material.
- Dado que a geração falha, então a sessão não é criada, vejo que houve um erro e posso tentar de novo.
- Dado que nenhum PDF está selecionado, então não consigo confirmar.
- Só PDFs prontos podem ser escolhidos; os que estão processando não aparecem.
- Dado uma disciplina sem PDF pronto, quando abro "Nova sessão", então vejo que preciso enviar um PDF antes, ou esperar o processamento terminar, se houver PDF processando.
- Dado que já existe uma sessão em andamento na disciplina (de qualquer tipo), quando abro "Nova sessão", então escolho entre retomá-la (US-16) ou encerrá-la (US-17) antes de criar outra. Enquanto uma sessão está sendo preparada, não posso criar outra.

### US-14 Responder questão

Como aluno, quero responder uma questão por vez e saber na hora se acertei, para descobrir o que não entendi.

**Critérios de aceite:**

- Dado uma questão, então vejo o enunciado e as alternativas; respondo na ordem da sessão, sem pular.
- Dado que escolho uma alternativa e confirmo, então a resposta é gravada naquele momento, corrigida pelo gabarito, e não pode mais ser trocada.
- Dado um acerto, então vejo que acertei e sigo para a próxima.
- Dado um erro, então vejo a alternativa correta e a explicação (US-15) antes de seguir.
- Dado que respondo a última questão, então a sessão passa a concluída e vejo o resultado: acertos sobre questões respondidas, e um atalho para refazer as que errei se houve erro.

### US-15 Ver explicação

Como aluno, quero uma explicação ligada ao material quando erro, para entender a resposta e conferir com o que o professor ensinou.

**Critérios de aceite:**

- Dado um erro, então a explicação aparece junto com a citação: o nome do PDF e o número da página.
- Dado um acerto, então nenhuma explicação aparece.

### US-16 Retomar sessão

Como aluno, quero continuar uma sessão de onde parei, para não perder o que já respondi.

**Critérios de aceite:**

- Dado uma sessão em andamento, quando abro a disciplina, então vejo a sessão com quantas questões faltam e a opção de retomar.
- Dado que retomo, então volto à primeira questão sem resposta; as respostas já dadas continuam gravadas.

### US-17 Encerrar sessão

Como aluno, quero encerrar uma sessão que não vou terminar, para começar outra.

**Critérios de aceite:**

- Dado uma sessão em andamento, quando a encerro, então ela passa a concluída, as respostas dadas ficam no histórico e as questões sem resposta voltam a ser inéditas.
- Dado que encerro uma sessão sem nenhuma resposta, então ela é apagada.

### US-18 Reportar questão

Como aluno, quero marcar uma questão com problema, para que ela não atrapalhe meu estudo nem meu histórico.

**Critérios de aceite:**

- Dado uma questão na tela, respondida ou não, quando a reporto, então escolho um motivo: gabarito errado, fora do material ou confusa.
- Dado que confirmo o reporte, então o motivo fica registrado, a questão nunca mais aparece, a resposta a ela (se houver) não conta no histórico e a sessão segue para a próxima questão.
- Dado que reporto a última questão sem resposta, então a sessão passa a concluída como na US-14.
- O reporte não pode ser desfeito.

## Histórico e refazer

**Caso de uso:** o aluno vê o que já respondeu e volta às questões que errou.

1. Aluno vê as sessões da disciplina e o detalhe de cada uma → US-19
2. Aluno refaz as questões que errou → US-20, que segue como uma sessão (US-14 a US-18)

### US-19 Ver histórico

Como aluno, quero ver as sessões que fiz numa disciplina, para revisar meus erros.

**Critérios de aceite:**

- Dado uma disciplina com sessões, quando abro o histórico, então vejo cada sessão com data, tipo (nova ou refazer), estado e acertos sobre questões respondidas.
- Dado que abro uma sessão, então vejo cada questão respondida com a minha resposta, o gabarito, a explicação e a citação.
- Dado uma disciplina sem sessões, quando abro o histórico, então vejo um convite para criar a primeira.
- Questões reportadas e as respostas a elas não aparecem no histórico.

### US-20 Refazer as que errei

Como aluno, quero refazer só as questões que errei, para corrigir minhas lacunas.

**Critérios de aceite:**

- Dado uma disciplina com questões a refazer, então vejo quantas são e a opção de refazer.
- Dado que escolho 5, 10 ou 20 (padrão 10), quando confirmo, então a sessão começa na hora, sem preparação, com questões a refazer.
- Dado menos questões a refazer que as pedidas, então a sessão vem com as que existem.
- Dado nenhuma questão a refazer, então a opção fica indisponível com a mensagem "nenhuma questão a refazer".
- Dado que acerto uma questão a refazer, então ela deixa de ser questão a refazer; se erro de novo, ela continua.
- Vale a regra de uma sessão em andamento por disciplina (US-13).
