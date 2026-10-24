# 0003. Migrations versionadas desde o primeiro dia

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O modelo de dados (`docs/data-model.md`) é escrito antes do código, mas alguma tabela ou coluna ainda vai aparecer durante a implementação, e isso é normal. O risco é o banco e a documentação divergirem, ou o banco de um ambiente ficar diferente do de outro.

## Decisão

- Toda mudança no esquema do banco (ADR-0001) é uma migration versionada no repositório, desde a primeira tabela. Nada é alterado à mão no banco.
- O ERD e o dicionário de dados em `docs/data-model.md` são atualizados no mesmo commit da migration que muda o esquema.

## Alternativas consideradas

- **Gerar o esquema a partir dos modelos da aplicação, sem migrations.** Rápido no começo, mas não guarda o histórico das mudanças nem permite aplicá-las em ordem num banco que já tem dados, o que será obrigatório depois do deploy.
- **Começar sem migrations e introduzi-las no deploy.** Exige reconstruir o histórico depois, justo quando o banco de produção passa a existir.

## Consequências

- Qualquer pessoa sobe o banco do zero rodando as migrations em ordem.
- Um commit que muda o esquema sem atualizar `docs/data-model.md` está incompleto.
- A ferramenta de migrations é escolhida junto com a linguagem.
