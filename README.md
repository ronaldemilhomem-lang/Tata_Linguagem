# Tatá — linguagem de programação

Projeto de linguagem de propósito geral em português brasileiro, com tipagem estática, inferência de tipos, orientação a objetos opcional e segurança de memória por padrão. Alvo inicial: Windows 11 x64, compilação nativa AOT, funcionamento offline e extensão `.tata`.

## Estado do projeto

A especificação documental 1.0 consolida dez etapas de projeto e 221 decisões. A arquitetura normativa prevê Rust, Tatá IR, LLVM/LLD e executáveis PE32+. Os protótipos do compilador e a extensão VS Code são entregas separadas; conformidade de produção e desempenho ainda precisam ser comprovados.

Tatá Visual, interoperabilidade segura com bibliotecas externas, biblioteca de segurança e Tatá Studio são propostas futuras, não recursos já implementados.

## Organização prevista

- `especificacao/`: documentação normativa e gramática.
- `compilador/`: código e testes do compilador.
- `biblioteca/`: biblioteca padrão e futuras extensões.
- `extensao-vscode/`: integração com o editor.
- `docs/`: planejamento e registros de decisões.

A licença MIT é proposta, sujeita à aprovação e revisão de dependências.
