# 0004. Diagramas em Mermaid, versionados junto do código

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

A documentação tem diagramas de fluxo de telas, de classes, de estados, de sequência, o ERD e o diagrama de containers. Diagramas em ferramentas externas ficam desatualizados porque mudam fora do repositório, e uma imagem não mostra num diff o que mudou.

## Decisão

Os diagramas da documentação são escritos em Mermaid, dentro dos arquivos Markdown de `docs/`, e mudam no mesmo commit que a mudança que descrevem.

Um desenho no Excalidraw ou no Figma pode existir como complemento (por exemplo, nos wireframes), linkado no documento, mas não substitui o texto nem o diagrama em Mermaid.

## Alternativas consideradas

- **Imagens exportadas (PNG, SVG) de ferramentas de desenho.** Não mostram a mudança num diff e dependem de quem tem o arquivo original.
- **PlantUML.** Também é texto, mas o GitHub e a maioria dos editores não o exibem sem configuração; o Mermaid aparece direto.

## Consequências

- Revisar um diagrama é revisar um diff de texto.
- Diagramas que o Mermaid não desenha bem ficam como complemento externo, linkado.
