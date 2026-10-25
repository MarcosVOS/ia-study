# PRD: IA Study

| Campo  | Valor      |
| ------ | ---------- |
| Autor  | Marcos     |
| Status | Aprovado   |
| Versão | 0.4        |
| Data   | 2026-10-24 |

## Visão

Para alunos universitários que acham que entenderam a matéria e descobrem tarde que não, o IA Study é uma plataforma de estudo que transforma o material da disciplina em questões com explicação citada, revelando as lacunas antes da prova.

## Problema

Um aluno universitário lê o material da disciplina, sente que entendeu e só descobre que não entendeu quando tenta aplicar. Às vezes não tinha entendido nada.

Reler cria uma ilusão de competência: o conteúdo parece familiar, então parece conhecido. A lacuna aparece tarde, quando o aluno tenta aplicar o conteúdo, e aparece sem nenhuma explicação junto.

São dois problemas, portanto:

1. **Não saber o que não sabe.** O aluno não consegue dizer, antes de aplicar o conteúdo, quais partes deixou passar.
2. **Não ter entendido.** Encontrar a lacuna não basta; o aluno precisa de uma explicação ligada ao material que a disciplina de fato ensina.

## Para quem

Alunos universitários se preparando para uma prova a partir do material que a disciplina fornece (slides e PDFs do professor).

## O que fazem hoje em vez disso

Leem o material e depois tentam aplicar. Aplicar é o único teste que têm, e ele vem depois da sessão de estudo, não durante. Nada registra o que erraram, então a próxima sessão de estudo começa do zero.

## Produto

Uma plataforma web onde o aluno envia o próprio material da disciplina e pratica com questões de múltipla escolha geradas a partir dele. Quando erra, recebe uma explicação que cita o trecho do material de onde a resposta vem, para poder conferir com o que o professor ensinou.

## Escopo (MVP)

- **Contas.** Cadastro, login, logout, recuperação de senha e exclusão de conta. Excluir a conta apaga todos os dados do aluno.
- **Disciplinas.** O aluno cria uma disciplina (ex.: _Gestão e Qualidade de Software_) e envia PDFs para ela. O nome da disciplina pode ser corrigido depois. Apagar uma disciplina apaga tudo dela: PDFs, questões, sessões e respostas. Antes de apagar, uma confirmação diz quantos PDFs e sessões vão sumir.
- **Busca nas listas.** Busca por nome na lista de disciplinas e na lista de PDFs de uma disciplina. A busca ignora maiúsculas e acentos e encontra parte do nome: "qualidade" ou "gestao" encontram _Gestão e Qualidade de Software_. Com mais de uma palavra, todas precisam aparecer no nome, em qualquer ordem.
- **Material.** Apenas PDFs com texto selecionável. Um PDF escaneado (só imagem) é recusado com uma mensagem clara. Apagar um PDF apaga as questões geradas a partir dele e as respostas a elas, que saem do histórico. Numa sessão em andamento, as questões desse PDF saem da sessão; se não sobra questão sem resposta, a sessão passa a concluída, e se não sobra questão nenhuma, a sessão é apagada.
- **Sessão de questões.** Sobre todos ou alguns PDFs de uma disciplina. O aluno escolhe 5, 10 ou 20 questões; o padrão é 10. As questões são geradas quando a sessão é criada; enquanto isso, o aluno vê que a sessão está sendo preparada. Toda sessão traz questões que o aluno ainda não viu. Se o material escolhido rende menos questões inéditas que as pedidas, a sessão vem com as que restam e avisa quantas são. Se não rende nenhuma, a sessão não é criada, e o aluno vê três saídas: refazer as que errei, escolher outros PDFs ou enviar mais material.
- **Questões.** Apenas múltipla escolha. A correção é exata e não depende da IA.
- **Explicação.** Numa resposta errada, uma explicação baseada no material, citando a página de onde vem.
- **Histórico.** Cada resposta é gravada no momento em que é dada. Uma sessão abandonada no meio fica _em andamento_ e pode ser retomada de onde parou; as respostas já dadas contam no histórico. Cada disciplina tem no máximo uma sessão em andamento: para criar outra, o aluno retoma ou encerra a atual. Encerrar conclui a sessão e devolve as questões sem resposta às inéditas.
- **Refazer as que errei.** O aluno pode refazer só as questões que errou, considerando todas as sessões de uma disciplina. Questões já vistas só voltam por esse caminho.
- **Segurança básica.** Senhas guardadas com hash. Cada aluno acessa apenas os próprios dados: disciplinas, PDFs, sessões e histórico.
- **Reportar questão.** Um botão "questão com problema" com um motivo: _gabarito errado_, _fora do material_ ou _confusa_. Uma questão reportada nunca mais aparece, a resposta do aluno a ela não conta no histórico, e o motivo fica registrado.

## Não-objetivos

Fora do MVP, para fases seguintes:

- **Resumos.** Atendem a material longo, não às lacunas que este produto ataca.
- **Flashcards.** Atendem ao esquecimento, não às lacunas que este produto ataca.
- **Revisão adaptativa** (o sistema decide o que revisar e quando). Precisa antes do histórico de respostas; o MVP produz esse histórico.
- **Gamificação** (sequência de dias, pontos, progresso por disciplina). Precisa do histórico de respostas, como a revisão adaptativa. Cuidado: premiar quantidade de questões respondidas incentiva responder sem entender e recria a ilusão de competência; deve premiar erros corrigidos depois no "refazer as que errei".
- **Tutor conversacional com contexto.** Ataca o "não ter entendido" além da explicação única do MVP. Cada conversa é mais um ponto onde a IA pode errar; precisa citar o material como a explicação cita.
- **Relatório de desempenho.** Mostra onde o aluno mais erra. Precisa do histórico do MVP; por assunto, exige classificar as questões por tema.
- **Simulados** (tempo limite, nota final). Uma sessão de 20 questões já cobre o conteúdo; o simulado acrescenta só o formato de prova.
- **Metas de estudo.** Mesmo cuidado da gamificação: meta de quantidade premia volume, não entendimento.
- **Notificações e lembretes.** Sem a revisão adaptativa, o lembrete não sabe o que pedir para revisar e vira só um aviso genérico de "volte a estudar".
- **Questões abertas.** A IA também teria que corrigi-las, o que é um segundo ponto onde ela pode errar, e uma correção errada reforça a ilusão de competência.
- **PDFs escaneados (OCR).** Um problema à parte.
- **Busca no texto dos PDFs.** O próprio PDF aberto já resolve com a busca do leitor.
- **Filtro do histórico** (por PDF e por resultado). O "refazer as que errei" já cobre o uso principal no MVP.
- **Adequação completa à LGPD** (política de privacidade, registro de consentimento, relatório de dados do titular). O básico de segurança está no escopo.
- **Hospedagem durante a construção.** Enquanto o MVP é construído, existe apenas o ambiente de desenvolvimento local. O deploy é o último passo da ordem de entrega.

## Sucesso

- **Piloto:** o autor deste projeto, que é o primeiro usuário, estudar _Gestão e Qualidade de Software_ respondendo sessões em vez de reler, e pelo menos parte dos erros corrigidos pelo "refazer as que errei" forem de assuntos que o autor achava que tinha entendido.
- **Produto:** entre os alunos que fizeram pelo menos 3 sessões, a proporção que volta a fazer uma sessão na semana seguinte. A meta é 30%: uma aposta sem dado de base, revisada junto com a métrica.
- **Sinal precoce:** a proporção de questões reportadas nas primeiras sessões. Acima de cerca de 20%, o problema está na geração das questões, não no resto do produto.
- **Revisão:** o piloto, depois das primeiras 10 sessões; a métrica de produto, quatro semanas após o lançamento. Ambos pelo autor.

## Risco principal

**Qualidade das questões.** Se o gabarito errar com frequência, ou a citação apontar para o trecho errado, nada mais no produto importa. Isso é verificado primeiro, antes de construir qualquer tela: pegar um PDF real da disciplina e pedir a um modelo de IA, num chat comum, 10 questões de múltipla escolha com explicações e páginas citadas. Depois conferir cada uma à mão. Se a qualidade for baixa demais, melhorar a geração vira o projeto antes de qualquer outra coisa.

## Ordem

1. Teste manual da qualidade das questões.
2. Fundação do projeto, contas e disciplinas com envio de PDF.
3. Sessão de questões com explicação, citação e reportar questão.
4. Histórico e refazer as que errei.
5. Deploy em produção: critério de lançamento.

As stories de cada fase e o que vem depois do MVP estão em `docs/roadmap.md`.
