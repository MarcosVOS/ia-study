# 0001. PostgreSQL como banco de dados

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O domínio (`docs/domain-model.md`) é relacional: uma cadeia de posse aluno → disciplina → PDF → questão, e sessão → questão da sessão → resposta, com exclusões em cascata. Várias invariantes precisam ser garantidas pelo banco, e não só pela aplicação:

- nome único de disciplina e de PDF, ignorando maiúsculas e acentos (invariantes 3 e 4);
- no máximo uma sessão em andamento ou preparação sendo preparada por disciplina (invariante 8);
- a sessão nasce com todas as questões de uma vez (invariante 9);
- no máximo uma resposta por questão da sessão e um reporte por questão (invariantes 14 e 17).

O volume do MVP é pequeno (RNF-08: 1.000 alunos; RNF-09: 50 simultâneos), mas há escrita concorrente: as respostas dos alunos e a preparação das sessões em segundo plano (RF-22).

As decisões de autenticação, armazenamento e fila dependem do banco escolhido, por isso esta vem primeiro.

## Decisão

Usar PostgreSQL como único banco de dados do MVP.

- As invariantes acima são garantidas no banco: chaves estrangeiras com exclusão em cascata, índices únicos (inclusive parciais e por expressão, para nomes sem maiúsculas e acentos, com a extensão `unaccent`) e transações.
- O mesmo PostgreSQL roda no DEV (ADR-0005) e em produção.

## Alternativas consideradas

- **SQLite.** Mais simples de subir, mas aceita um escritor por vez no banco inteiro, o que pesa com a preparação em segundo plano escrevendo enquanto os alunos respondem. Também não oferece comparação sem acentos pronta.
- **MySQL.** Atenderia o volume, mas não traz nada que o PostgreSQL não tenha para este domínio, e os índices parciais (necessários para a invariante 8) não existem nele.
- **Banco de documentos (MongoDB e similares).** O domínio é feito de relações e cascatas; garantir as invariantes ficaria a cargo da aplicação.

## Consequências

- As invariantes de unicidade e de posse não dependem de cada rota lembrar de checá-las.
- O PostgreSQL passa a ser uma dependência do ambiente DEV.
- Fica aberta a opção de rodar a fila dentro do próprio PostgreSQL, a ser decidida no ADR de fila e worker.
