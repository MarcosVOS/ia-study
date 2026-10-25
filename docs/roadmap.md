# Roadmap

As stories de `docs/user-stories.md` agrupadas em fases. Cada fase diz o que entrega e o que desbloqueia. A ordem segue o risco: primeiro a qualidade das questões, que é o risco principal do PRD; depois o que o piloto precisa para começar.

## MVP

| Fase | Entrega | Stories | Desbloqueia |
| ---- | ------- | ------- | ----------- |
| 1. Qualidade das questões | Teste manual: um PDF real da disciplina, 10 questões geradas num chat comum com explicação e página citada, cada uma conferida à mão. | — | A decisão de seguir. Se a qualidade for baixa demais, melhorar a geração vira o projeto antes de qualquer outra fase. |
| 2. Fundação, contas, disciplinas e PDFs | Primeiro a fundação: o projeto sobe no DEV seguindo o README, com contrato, migrations, erros, observabilidade, testes e CI funcionando num endpoint de health. Depois o aluno cria a conta, organiza disciplinas e envia o material. | US-01 a US-12 | O material carregado, que é a entrada de toda sessão. |
| 3. Sessão de questões | O aluno pratica com questões inéditas, vê a explicação no erro, retoma, encerra e reporta. | US-13 a US-18 | O início do piloto e a medição do sinal precoce (proporção de questões reportadas). As respostas começam a formar o histórico. |
| 4. Histórico e refazer | O aluno revê as sessões e refaz as questões que errou. | US-19, US-20 | O critério do piloto (erros corrigidos pelo refazer) e a revisão do piloto, depois das primeiras 10 sessões. |
| 5. Deploy em produção | O produto no ar, cumprindo os requisitos não funcionais. É o critério de lançamento. | — | Outros alunos e a métrica de produto (retorno na semana seguinte), revisada quatro semanas após o lançamento. |

Reportar questão (US-18) fica na fase 3, e não na 4, para que as primeiras sessões do piloto já meçam o sinal precoce.

## Depois do MVP

Backlog agrupado pelo que cada item precisa, sem ordem fixa. A próxima fase é escolhida na revisão do piloto e na revisão da métrica de produto, com os dados de uso que o MVP produz.

| Precisa de | Itens |
| ---------- | ----- |
| Histórico de respostas (fase 4) | Revisão adaptativa; relatório de desempenho (por assunto, exige classificar as questões por tema); filtro do histórico por PDF e por resultado. |
| Revisão adaptativa | Notificações e lembretes: sem ela, o lembrete não sabe o que pedir para revisar. |
| Histórico, premiando erros corrigidos no refazer e não volume | Gamificação; metas de estudo. |
| Só a sessão de questões (fase 3) | Simulados (tempo limite, nota final); questões abertas (a IA também corrigiria). |
| Nada do MVP | Resumos; flashcards; tutor conversacional com contexto; PDFs escaneados (OCR); busca no texto dos PDFs; adequação completa à LGPD. |

Os motivos de cada item ficar fora do MVP estão nos não-objetivos do PRD.
