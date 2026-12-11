# Evolução da Tatá

Registro de propostas discutidas em 10/12/2026. Não altera a especificação normativa 1.0 e não constitui evidência de implementação.

## Tatá Visual
Biblioteca gráfica para aplicações desktop nativas, inspirada na separação de estrutura e estilo do HTML/CSS, sem exigir navegador. Componentes e APIs em português: janelas, botões, menus, abas, temas, texturas, gradientes, sombras, transparência, animações, transições e componentes personalizados. Layout adaptável, acessibilidade, teclado, escalonamento DPI, fontes e renderização acelerada devem ser avaliados. Direct2D e DirectWrite são candidatos para Windows. Começar com janela, desenho de texto e eventos; adicionar layout, estilos, widgets e testes antes de ampliar o escopo.

## Interoperabilidade
Investigar pontes controladas para bibliotecas C e C++ via ABI C e wrappers auditáveis. Não converter automaticamente o código original. A API pública em Tatá deverá respeitar propriedade, limites, duração de vida, erros, ABI e isolamento conforme a especificação. FFI pública insegura não está autorizada na edição 1.0; uma extensão futura requer revisão normativa e testes. Código estrangeiro não herda as garantias da Tatá.

## Segurança cibernética
Proposta de biblioteca tata.seguranca para criptografia com implementações consolidadas, verificação de integridade, análise de arquivos e redes, auditoria autorizada e ferramentas defensivas. Evitar algoritmos criptográficos próprios e testar contratos de segurança. Não faz parte da biblioteca padrão já especificada.

## Tatá Studio
Aplicativo de referência escrito em Tatá quando houver suporte suficiente: editor de texto, abas, explorador de arquivos, realce, temas, ícones, terminal e integração explícita com o compilador. Começar com editor simples e evoluir para ambiente de desenvolvimento. A extensão VS Code existente continua útil independentemente do Studio.

## Prioridades propostas
1. Consolidar e verificar os protótipos do compilador contra a especificação 1.0; preservar as versões anteriores.
2. Implementar e validar runtime, biblioteca essencial, diagnósticos e ferramentas offline.
3. Projetar e validar a API gráfica em paralelo sem alterar a semântica da linguagem.
4. Criar um aplicativo desktop de referência; medir desempenho e consumo.
5. Avaliar interoperabilidade segura e bibliotecas especializadas.

## Migração
A biblioteca de arquivos contém a especificação e o pacote completo do projeto 1.0, a gramática, o catálogo de biblioteca, o código-fonte da extensão VS Code 0.1.0 e pacotes de compilador até 0.9.0. A presença desses artefatos na biblioteca não significa que todos estejam no GitHub. Preservar os originais, conferir inventários e hashes, revisar licenças e evitar publicar credenciais, caches ou executáveis não verificados. Nenhuma versão estável ou benchmark de produção é declarado aqui.
