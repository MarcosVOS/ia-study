# 0017. Testes de unidade e de integração contra serviços reais

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

Boa parte das regras do domínio é garantida pelo banco: unicidade de nomes, uma sessão em andamento por disciplina, exclusões em cascata (ADR-0001). O RNF-18 exige um teste de isolamento entre alunos em 100% das rotas que recebem um id. A fila (ADR-0008) e o armazenamento (ADR-0007) também têm regras que só aparecem com o serviço de verdade. A geração de questões depende de um provedor de IA externo, pago e não determinístico.

## Decisão

**Testes de unidade** para as regras que não dependem de I/O:

- no Go: correção da resposta pelo gabarito, conceitos derivados (questão inédita, a refazer, acertos), normalização de nomes para comparação, montagem do cursor (ADR-0014), validação da resposta da IA (4 alternativas, um gabarito, citação para uma página que existe);
- no front-end, com Vitest: lógica das telas que não depende da API.

**Testes de integração** contra serviços reais, subidos em containers pelos próprios testes (Testcontainers):

- PostgreSQL com todas as migrations aplicadas (ADR-0003). As consultas do `sqlc`, as invariantes do banco e as exclusões em cascata são testadas no banco de verdade, nunca num banco simulado;
- MinIO, para o fluxo de envio e exclusão de PDFs;
- a fila do River, com os workers rodando dentro do teste;
- a API pelo HTTP, contra o contrato (ADR-0010).

**Teste de isolamento (RNF-18):** um teste que percorre todas as rotas do contrato que recebem um id e confere que, com o id de outro aluno, a resposta é `404` (ADR-0013). Uma rota nova entra no teste automaticamente, porque a lista vem do contrato.

**A IA nunca é chamada nos testes.** O provedor fica atrás de uma interface no Go, e os testes usam uma implementação falsa que devolve questões fixas, inclusive respostas inválidas, para testar a validação, e falhas, para testar as novas tentativas e o estado `failed`.

O CI roda os dois tipos de teste em todo pull request para o `main`.

## Alternativas consideradas

- **Banco simulado (mocks do acesso a dados) nos testes de integração.** Mais rápido, mas não testa as invariantes, que estão no banco, nem as consultas reais.
- **Testes de ponta a ponta no navegador (Playwright) desde o início.** Pegariam erros de integração entre o front-end e a API, mas são lentos e frágeis enquanto as telas mudam. Ficam para depois que as telas se estabilizarem.

## Consequências

- O CI e a máquina de quem desenvolve precisam de Docker para os testes de integração.
- A qualidade das questões geradas não é coberta por testes automatizados; ela é medida pelos reportes (sinal precoce do PRD) e pelo teste da fase 1.
