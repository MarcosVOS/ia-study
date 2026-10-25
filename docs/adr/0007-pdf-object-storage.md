# 0007. PDFs num armazenamento compatível com S3 e texto das páginas no PostgreSQL

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O aluno envia PDFs de até 20 MB e 300 páginas (RNF-07), estimados em 50 GB para 1.000 alunos (RNF-10). A geração de questões e a citação usam o texto de cada página (entidade Página, `docs/domain-model.md`). Nenhuma tela do MVP abre o PDF original: a citação mostra o nome do PDF e o número da página.

Guardar o PDF original não é exigido pelo MVP, mas permite reprocessá-lo depois, com um extrator melhor ou para mostrar a página citada, sem pedir que o aluno envie de novo.

## Decisão

- **O PDF original fica num armazenamento de objetos compatível com S3**, num bucket privado. No DEV, o MinIO roda como container. Em produção, o serviço é escolhido junto com a hospedagem.
- **O texto de cada página fica no PostgreSQL** (ADR-0001), na entidade Página. A geração e a citação leem só o banco, nunca o arquivo.
- O objeto é guardado com uma chave derivada do id do PDF, nunca do nome enviado pelo aluno. O bucket não tem acesso público, e o MVP não tem URL de download.
- **Ordem do envio:** a API grava o objeto e só depois cria o PDF no banco, já com o job de processamento (ADR-0008). Se o banco falhar, sobra um objeto sem PDF, que a limpeza periódica apaga depois de 24 horas. Nunca existe PDF no banco sem objeto.
- **Exclusão:** apagar um PDF, uma disciplina ou uma conta apaga as linhas no banco na mesma transação e cria um job que apaga os objetos em seguida (RNF-23).
- **Backup:** o bucket tem um backup diário guardado por 7 dias, como o banco (RNF-13). Como fazer isso depende do serviço escolhido na hospedagem.

## Alternativas consideradas

- **Guardar só o texto e descartar o arquivo.** Mais simples (sem serviço de armazenamento e com um backup só), mas impede reprocessar sem pedir o PDF de novo ao aluno.
- **Arquivo no disco do servidor.** Amarra a aplicação a uma máquina, impede que a API e os workers rodem em máquinas diferentes e separa o backup.
- **Arquivo no PostgreSQL (`bytea`).** Junta 50 GB de binários ao banco, o que deixa backups e restauração (RTO de 4 h, RNF-13) lentos para um conteúdo que quase nunca é lido.

## Consequências

- O DEV ganha um container a mais (MinIO).
- Duas fontes de dado para manter coerentes: o banco é a referência, e um objeto sem PDF no banco é lixo a limpar.
- Reprocessar todos os PDFs com outro extrator passa a ser um job, sem envolver o aluno.
