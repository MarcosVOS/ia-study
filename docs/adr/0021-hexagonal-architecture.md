# 0021. Arquitetura hexagonal no back-end

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

O back-end é um módulo Go com dois executáveis, `api` e `worker` (ADR-0009), e as mesmas regras rodam pelos dois: a preparação da sessão começa numa requisição e termina num job, e apagar um PDF ajusta sessões que o worker pode estar criando. O domínio tem regra de verdade: 19 invariantes, três máquinas de estado (PDF, preparação, sessão), conceitos derivados (questão inédita, a refazer, acertos) e a correção pelo gabarito (`docs/domain-model.md`).

Três decisões anteriores moldam a estrutura do código:

- as invariantes são garantidas também pelo banco, com índices únicos, chaves compostas e cascata (ADR-0001, `docs/data-model.md`);
- o job nasce na mesma transação que o dado que o motiva (ADR-0008, regra 1);
- os testes rodam contra o PostgreSQL real, e a IA fica atrás de uma interface com implementação falsa (ADR-0017).

O projeto também é de estudo: aprender a estruturar um back-end em Go faz parte do objetivo (ADR-0009).

## Decisão

**Arquitetura hexagonal**, em três camadas, dentro de `api/internal/`:

| Camada | Conteúdo | Pode importar |
| ------ | -------- | ------------- |
| `domain/` | Entidades e regras puras, por agregado. Sem SQL, sem HTTP, sem River. | Só a biblioteca padrão. |
| `app/` | Casos de uso, por capacidade, e as portas de saída que eles usam. | `domain/`. |
| `adapters/in/` | Portas de entrada: o HTTP (a interface gerada do contrato, ADR-0010) e os workers do River. Traduzem para os casos de uso e de volta, sem regra. | `app/`, `domain/`. |
| `adapters/out/` | Implementações das portas: PostgreSQL (com `sqlc`), armazenamento de PDFs, IA, e-mail, eventos. | `app/`, `domain/`. |

A regra de dependência (`adapters → app → domain`, nunca ao contrário) é conferida no CI por um linter de imports (`depguard`, no `golangci-lint` do ADR-0019).

Quatro regras adaptam o padrão a este projeto:

1. **Um repositório por agregado, não por tabela.** Os agregados são `User` (`users`, `sessions`, `password_resets`, `login_attempts`), `Subject`, `Document` (com `pages`), `Question` (com `options` e `reports`), `QuizPreparation` (com `quiz_preparation_documents`) e `Quiz` (com `quiz_questions` e `answers`).
2. **Toda escrita passa por uma porta `UnitOfWork`.** O caso de uso pede a transação e recebe, ligados a ela, os repositórios e a fila de jobs. Assim o dado e o job nascem juntos (ADR-0008), e as transações que atravessam agregados (apagar PDF, criar a sessão a partir da preparação, reportar) usam o mesmo caminho que as outras.
3. **Sem repositórios falsos.** Os casos de uso são testados contra o PostgreSQL real; o `domain/` é testado por unidade, sem nada falso. Implementações falsas existem só para o que é externo: IA, e-mail e armazenamento (ADR-0017).
4. **As invariantes continuam no banco.** O domínio confere antes, para devolver o erro certo; o índice único é a garantia contra a corrida. O adaptador do PostgreSQL traduz a violação de cada restrição para o erro de domínio correspondente, num lugar só.

As portas são declaradas em `app/`, por quem as usa, e não nos adaptadores.

## Alternativas consideradas

- **Pacotes por capacidade, sem camada de domínio separada** (`account/`, `quiz/`… com regras e SQL juntos, e interfaces só para IA, armazenamento e e-mail). Cerca de 30 a 40% menos código no back-end do MVP, sem mapeamento entre as structs do `sqlc` e as entidades. Perde a camada de regras puras e o aprendizado do padrão. É a saída se a estrutura atrasar o piloto: achatar `app/` e `adapters/out/postgres` não toca o `domain/`.
- **Pacotes por camada técnica** (`handlers/`, `services/`, `repositories/`). Espalha cada funcionalidade em três pastas sem separar as regras do I/O; a regra de uma sessão em andamento acabaria repetida no service e no handler.
- **Um repositório por tabela.** Quinze interfaces, e quase toda transação atravessaria várias delas.

## Consequências

- As regras do domínio são lidas e testadas sem banco nem rede.
- Cada agregado tem duas representações: a linha gerada pelo `sqlc` e a entidade do domínio, com a conversão no adaptador.
- Um caso de uso novo que grava sempre usa a `UnitOfWork`; não existe gravação fora de uma transação.
- O `golangci-lint` do CI ganha a configuração do `depguard` com as camadas.
