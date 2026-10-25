# 0022. SeaweedFS no lugar do MinIO no DEV e nos testes, com o aws-sdk-go-v2

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

O ADR-0007 guarda os PDFs num armazenamento compatível com S3 e roda o MinIO como container no DEV; o ADR-0020 fixa a mesma versão no Docker Compose e no Testcontainers. Os ADRs 0008, 0016, 0017 e 0019 citam o MinIO pelo mesmo motivo.

A MinIO Inc. deixou de publicar as imagens Docker da edição comunitária em outubro de 2025, passando a distribuí-la só como código-fonte, e arquivou o repositório em fevereiro de 2026, voltado à edição comercial (AIStor). Em outubro de 2026, `minio/minio` no Docker Hub não existe mais, e `quay.io/minio/minio` exige autenticação. Usar o MinIO obrigaria a compilar e manter uma imagem própria de um projeto sem manutenção.

O armazenamento do DEV e dos testes só precisa falar o protocolo S3 num nó só: produção usa o serviço escolhido com a hospedagem (ADR-0007). O item 0001 do backlog é o primeiro a usá-lo, no `/readyz` (ADR-0015).

## Decisão

- **SeaweedFS** é o armazenamento compatível com S3 do DEV (Docker Compose) e dos testes (Testcontainers), num container só, em versão fixa e a mesma nos dois lugares. O próprio container cria o bucket privado e as credenciais a partir de variáveis de ambiente, sem container de inicialização.
- **`aws-sdk-go-v2`** é o cliente S3 do back-end, no adaptador de armazenamento de PDFs (ADR-0021) e na verificação do `/readyz`. O código não conhece o servidor do outro lado: endpoint, credenciais e bucket vêm de variáveis de ambiente (ADR-0005).

Onde os ADRs 0007, 0008, 0016, 0017, 0019 e 0020 dizem MinIO, vale o SeaweedFS. O restante desses ADRs não muda.

## Alternativas consideradas

- **MinIO na última imagem publicada.** Não está mais disponível sem autenticação, e ficaria congelada numa versão com uma CVE corrigida só depois do fim das imagens.
- **MinIO compilado do código-fonte.** Uma imagem própria para manter, de um projeto arquivado.
- **S3Proxy.** Um container leve, também Apache 2.0, mas com um mantenedor principal e menos uso que o SeaweedFS.
- **RustFS.** Simples de subir, mas ainda em alpha e com uma vulnerabilidade recente.
- **Garage.** Pede um container extra de bootstrap, um arquivo TOML e chaves com formato próprio; feito para clusters, pesado para o DEV. Licença AGPL.
- **`minio-go` como cliente.** API mais enxuta, mas mantido pela mesma empresa que abandonou a edição comunitária; o `aws-sdk-go-v2` é a referência do protocolo e serve a qualquer serviço que a hospedagem escolher.

## Consequências

- O DEV continua com um container de armazenamento, agora sem serviço de inicialização para criar o bucket.
- O Testcontainers usa um container genérico com a imagem do SeaweedFS, porque não há módulo pronto para ele.
- O `aws-sdk-go-v2` precisa ser configurado para endereçar o bucket pelo caminho e calcular checksums só quando a operação exige, o que evita incompatibilidades conhecidas com serviços S3 fora da AWS.
- Trocar o armazenamento do DEV de novo mexe só no Compose e nos testes, não no código.
