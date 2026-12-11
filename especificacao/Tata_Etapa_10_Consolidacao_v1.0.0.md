# Tatá — Etapa 10: especificação final e validação

TATA-SPEC-10 · versão documental 1.0.0 · 10/12/2026

**Resultado:** projeto da linguagem consolidado, 10 de 10 etapas documentadas. **Não existe compilador Tatá 1.0 de produção, instalador ou executável Tatá validado nesta entrega.** A edição de linguagem não é a versão do compilador. Desempenho nativo próximo de C/C++ permanece objetivo a provar.

## Entregas principais

- Tata_Especificacao_Oficial_v1.0.0.md: norma integrada, nove capítulos técnicos, 14 consolidações, EBNF, catálogo de códigos e políticas, exemplos e critérios, plano de implementação e índice de decisões.
- Tata_Gramatica_v1.0.0.ebnf: gramática final, mesmas produções e terminais da 0.8.0; comentário de identificação atualizado.
- Tata_Projeto_Linguagem_v1.0.0.zip: pacote completo com as nove etapas históricas preservadas, seus oito kits de validação, catálogo de biblioteca, especificação/gramáticas finais, 68 casos CF, modelos de integração, scripts verificadores, manifesto, critérios, plano e logs. Ver LEIA-ME.
- Dentro do pacote: catalogo_normativo_v1.0.0.json, rastreabilidade_v1.0.0.json, CONSOLIDACOES.md, CRITERIOS_ACEITACAO.md, PLANO_COMPILADOR.md, casos_conformidade.json, casos/CF*, executar_conformidade.py. O harness só inventaria casos por padrão; execução real exige compilador confiável e Windows x64 isolado explicitado.

## Decisões preservadas e conflitos fechados

Os 20 artefatos-base foram conferidos por SHA-256, assim como os inventários dos oito kits anteriores. DEC-01–207 permanecem registradas. Acrescentam-se DEC-208–221 para consolidar pontos expressamente listados em C01–C14. Ajustes são normativos nesta proposta de edição final, não reescrita silenciosa de documentos anteriores.

| Consolidação | Questão resolvida |
|---|---|
| C01 / DEC-208 | 47 palavras ativas (as quatro antigas reservas de exceção agora têm produção); E0215 histórico não emitível; nenhum novo token; papel de passar em tipo versus construtor. |
| C02 / DEC-209 | 36 predefinidos incluindo falha; membros qualificados podem ter nome protegido global; caminho do módulo não é alias; duas raízes. |
| C03 / DEC-210 | UCD16.0.0 congelada; aviso TATA-A1001 de confundibilidade; posição de byte/escalar/UTF16 distinta. |
| C04 / DEC-211 | falha selada, formato/igualdade estrutural e admissibilidade de tipos; intervalo não constante; predicados recursivos por chave de tipo concreta. |
| C05 / DEC-212 | Código público com prefixo TATA-, distinção de ABI e status de processo, formato de falha e nome simples de registro genérico. |
| C06 / DEC-213 | Padrão constante de registro não é inicializador puro de classe: sufixo e elegibilidade, listas/mapas por instância; distinguir erro estático e falha runtime. |
| C07 / DEC-214 | 23 recuperáveis (inclui F09) e três fatais; efeito de argumento de lançar não é implicitamente reconhecido; captura não cobre a própria cláusula. |
| C08 / DEC-215 | CFG/retorno/finalmente e publicação de objetos, reservas lógicas e cleanup; fatais não executam usuário. |
| C09 / DEC-216 | Inspeção: projeção integral e SHA-256 de JSON canônico sem LF, igualdade estrutural além do hash; diferença legítima de tipo não é equivalência. |
| C10 / DEC-217 | Envelope de diagnóstico JSON v1, campos/posições/códigos estáveis e stdout/stderr separados. |
| C11 / DEC-218 | Limites de ferramenta, E1001, segurança física de caminhos/pacotes e falhar fechado; preservar recursos de runtime definidos. |
| C12 / DEC-219 | Escopo da 1.0; licença aberta requerida, MIT ainda proposta; GUI declarativa como ideia futura, não novo dialeto. |
| C13 / DEC-220 | Evidência e critérios: sintaxe/oráculos não provam compilador, MET preservados. |
| C14 / DEC-221 | Encerramento do projeto documental, governança da futura implementação. |

Alguns modelos antigos tinham catálogos fechados de sua etapa (por exemplo REC da etapa 08 não conhecia F0901–06 da 09). O adaptador final integra esses catálogos apenas numa cópia em memória durante a validação. Ele não é implementação nativa; arquivos anteriores não foram modificados.

## Evidência efetivamente observada

Ambiente de desenvolvimento Linux x86-64, Python 3.12.16, Unicode de host 15.0.0, Node v24.22.3 (teste de regex auxiliar). A norma exige Unicode 16.0.0; não declarar conformidade integral do host.

| Verificação | Resultado | Limite |
|---|---|---|
| Integridade | 20 artefatos e oito inventários conferidos | Hashes não autenticam origem externa |
| Gramática | 85 produções nomeadas; 300 BNF; dois símbolos iniciais; 2.093/2.009 estados LR(1) e zero conflitos | Lexer/parser de referência |
| Vetores sintáticos 02 | 136/136 | Sem execução nativa |
| Fontes 03–09 | 315/315 | Resultado sintático esperado (inclui negativos) |
| Blocos marcados na documentação anterior | 118/118 | Sem execução |
| Fontes de benchmark | 10/10 | Somente sintaxe, não medição |
| Casos novos | 71/71 arquivos de 68 casos; 66 aceitos e cinco rejeitados no parser | 39 execuções previstas; 29 compilações rejeitadas previstas |
| Assinaturas de biblioteca | 120/120 conjuntos de falha compatíveis | Validação de catálogo |
| Integração transversal | 67/67 cenários dirigidos | Oráculos de valores/descritores e fixtures JSON, não fonte compilada |
| Regressões | 17/17 logs idênticos aos históricos | Reexecução de verificadores antigos, não repetir todos experimentos nativos antigos |
| Especificação final | 132/132 blocos marcados como Tatá | Reconhecimento sintático |
| Harness | Inventário conferido; 136 compilações, 78 execuções e 6 comparações EQ planejadas | Nenhum processo Tatá iniciado; não validado contra compilador Windows |

As referências históricas de protótipo C e testes ASan/UBSan da etapa 08 continuam nos documentos originais, com limitações originais. Nenhum benchmark ou resultado Windows da Tatá foi obtido na Etapa 10.

## Estado de implementação e critérios de aceitação

- Especificado: sintaxe, léxico, tipos, fluxo, módulos, OO, detalhar, memória/falhas/layout/ABI, biblioteca (7 módulos, 120 assinaturas, 5 registros, 2 constantes), ferramentas e ecossistema.
- Implementado somente para validação: verificadores sintáticos e modelos/oráculos parciais das etapas, extensão declarativa de editor como protótipo, integração de catálogos, manifesto e harness preparatório.
- Não implementado/validado em produção: frontend compilador completo, IR emitida por ele, LLVM/LLD real, runtime de produção, adaptadores Win32, kit, LSP/VSIX instalado, gerenciador e bibliotecas executáveis, metas de desempenho. Todos os 12 gates G01–G12 de produção estão pendentes. O plano de testes não autoriza aprovação sem evidência.
- As 11 metas MET originais permanecem. Exemplo: média geométrica tempo Tatá/referência nativa equivalente <=1,30, nenhuma tarefa >1,75; exe mínimo <=2 MiB; memória privada programa mínimo <=16 MiB; kit essencial offline <=250 MiB. São metas, não resultados.
- A liberação da 1.0 exige conformidade, segurança, offline e equivalência obrigatórias, resultados de benchmarks, auditoria de licenças e decisão de lançamento. Não reduzir escopo/metas para conseguir selo de aprovação.

## Riscos e pendências

Registro histórico R-01–99 preservado. R-100–107 adicionam integração de catálogos e provas, limites do compilador, cobertura de Windows/Unicode16, distribuição, desempenho e prevenção de ampliação prematura. Riscos técnicos altos continuam abertos:
- Dados oficiais UCD 16.0.0, fuzz do lexer/typechecker, provas de CFG/overflow/UB e quotas compilador.
- RC/COW, coleta de ciclos, slots e ordem de limpezas, cota e prova de frame real, ABI Win32; sanitizers, leak-check e fault injection.
- TOCTOU/reparse/identidade física, operações reais de arquivo/ZIP/cache/staging e recuperação do lock.
- Reprodutibilidade e licenças de LLVM/CRT/Unicode/kit; instalação Windows limpa, offline.
- Benchmarks C/C++ equivalentes e medição real dos MET-01–11; todos os casos de teste obrigatórios.
- Depurador avançado e GUI/banco/rede/jogos/áudio posteriores; proposta visual declarativa pode aproveitar a futura biblioteca gráfica sem exigir HTML/CSS como outro dialeto. A ideia não altera escopo da 1.0.

## Próximo projeto — construção do compilador

A proposta em PLANO_COMPILADOR.md organiza cinco fases: (1) bootstrap e frontend Rust, (2) semântica e Tatá IR, (3) backend nativo/runtime seguro, (4) biblioteca/ferramentas/kit offline, (5) auditoria, conformidade e desempenho. Não iniciar nenhuma dessas fases automaticamente. Decisões sobre ferramenta exata de empacotamento, versão do toolchain e licença autoral continuam a confirmar com evidência. A arquitetura de alto nível e critérios já foram preservados.

**Etapa 10 concluída em âmbito de especificação.** Não confundir 100% das dez etapas documentais com 100% de implementação. O próximo trabalho será autorizado separadamente pelo responsável.
