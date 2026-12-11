# Tatá — Especificação oficial da linguagem

**TATA-SPEC-1.0 • edição 1.0 • versão documental 1.0.0 • 10/12/2026**

**Estado:** projeto de linguagem consolidado (10/10 etapas); compilador, runtime, kit binário e validação de produção ainda pendentes. Esta edição é a referência de implementação, não release de software. Português brasileiro, UTF-8, .tata, Rust + Tatá IR + LLVM/LLD, AOT PE32+ Windows 11 x64. 

## Como usar esta especificação

1. Ler primeiro as consolidações C01–C14: elas fecham sobreposições e pendências das revisões de projeto. São a prioridade normativa para os pontos expressamente tratados; não substituem regras anteriores sem indicação.
2. Os capítulos S01–S09 reúnem o corpo técnico integral das seções especificativas anteriores, excluindo relatórios de atividade e listas históricas duplicadas. A numeração interna preserva a origem (S05.10.2 = seção 10.2 do documento 05). Referências antigas a Etapa N ou TATA-SPEC-N correspondem ao capítulo SN e ao arquivo histórico preservado. Frases de planejamento sobre etapa já encerrada têm caráter histórico: a regra específica do capítulo correspondente e C01–C14 fecham a questão. Para implementação e testes de produção, continuam requisitos, não resultados. Exemplos são ilustrações/expectativas, não execuções observadas.
3. A gramática TATA-GRAM-10 no anexo e no arquivo .ebnf é a gramática formal normativa. A seção S02 de vocabulário foi atualizada; E0215 permanece apenas código histórico não emitível. Não usar gramática histórica 0.2.0 para invalidar tentar/capturar/finalmente/lançar. Sintaxe contextual e semântica estão no texto.
4. O catálogo normativo legível por máquina é catalogo_normativo_v1.0.0.json; API exata da biblioteca está em Tata_Catalogo_Biblioteca_v0.9.0.json (hash fixado, conteúdo preservado). O registro rastreabilidade_v1.0.0.json indexa 221 decisões, 107 riscos, REQ, MET e ACE09 com fontes. As nove especificações e seus kits originais são preservados byte a byte no pacote final.
5. Em divergência, consultar C01–C14, capítulo específico e registro; se ainda houver questão não decidida, registrar uma revisão para aprovação em vez de inventar comportamento. O plano de implementação não autoriza relaxar requisito.
 
## Sumário

- Parte A — Consolidações C01–C14
- Parte B — Nove capítulos normativos (S01–S09)
- Parte C — Gramática final, vocabulário e catálogos
- Parte D — Exemplos oficiais e aceitação
- Parte E — Caminho de implementação e governança

# Parte A — Regras consolidadas


TATA-CONS-10, v1.0.0, 10/12/2026. Integra a especificação final. C01–C14 fecham pendências, sobreposições e casos limítrofes; não alteram a arquitetura nem ampliam a gramática. Documentos 01–09 permanecem intactos. Em conflito, prevalece a regra consolidada e a regra específica citada; não aplicar "documento mais recente vence tudo". Preservar regras anteriores não substituídas.

## C01 — Gramática e vocabulário (DEC-208)

Base: DEC-15–30, 125–150, 170, 181. A gramática TATA-GRAM-10 tem as produções e terminais de TATA-GRAM-08; só muda o comentário de identificação. As quatro reservas tentar, capturar, finalmente, lançar são ativas; 47 palavras-chave, zero reservas futuras. TATA-E0215 (reserva de extensão inativa no histórico 02) fica aposentado nesta edição, não reatribuir/reutilizar; não emitir esse código por tentar/capturar/finalmente/lançar ativos. Selecionar exatamente arquivo_entrada ou arquivo_modulo conforme papel, sem fallback. Parser aceitar a casca de pós-fixo não torna todo lugar/categoria bem formado; validar condições contextuais de 02–09. Manter precedência, indentação, gramática de blocos e proibições originais. Sem ponto e vírgula, palavra inglesa automática, comparação encadeada ou atribuição em expressão.

passar é no-op; em corpo de tipo não declara membro e pode coexistir com membros conforme produção, sem criar campo, slot ou inicialização. Em corpo de construtor é instrução real: não ignorar passar para satisfazer ancestral(...) como primeira instrução direta (DEC-104). Módulo importado não tem passar solto.

## C02 — Nomes, módulos e predefinidos (DEC-209)

Base: DEC-16–17, 29, 73–74, 89–92, 99–101, 171, 183, 197. Catálogo protegido: união exata dos nomes de TATA-SPEC-05 §3 com falha (08), não novas palavras-chave.
- Proibir declaração de nome não qualificado protegido, inclusive símbolo de topo, parâmetro de tipo/valor, local, binder de para/capturar, alias. Resolução não busca nome externo depois de erro de categoria.
- Membro qualificado de registro/classe/interface pode coincidir com predefinido global se for IDENTIFICADOR válido e satisfizer visibilidade/conflitos do tipo (06 §4.2). Ex.: este.mostrar e obj.texto não redefinem a intrínseca/tipo. Palavra reservada não pode ser membro.
- Segmento de caminho lógico é identificador válido NFC. Reserva biblioteca somente no primeiro segmento de namespace de módulo. Segmento final pode coincidir com nome protegido, mas o alias implícito desse nome é inválido: escrever importar util.texto como tx. Slugs de pacote têm recorte adicional.
- Identidade física e caminho relativo exato; chave portátil de colisão não serve para localizar nome diferente. Duas raízes, sem terceira. Entrada nunca importável, mesmo pública. Constantes de topo do módulo mesmo intercaladas com instruções; locais da entrada não são globais/capturáveis.

## C03 — Unicode, posições e aviso (DEC-210)

Base: DEC-15–17, 90, 187, 201–202. Versão exata 16.0.0 de UCD, XID, Default_Ignorable_Code_Point, Bidi_Control, NFC, casefold padrão completo, White_Space e case mapping; dados de UTS #39 da mesma versão para aviso. Manifesto/hashes dos dados e conformance. Não usar Unicode de Python/SO/ICU sem provar versão. Normalização de identificadores não normaliza conteúdo. 

Fechar aviso de confundibilidade: comparar esqueletos UTS #39 para nomes distintos simultaneamente visíveis em ambiente de resolução (excluir inacessíveis/ocultos; incluir predefinidos visíveis), e cada nome declarado com palavras reservadas. Membros: comparar no namespace da seleção estática, não receptores não relacionados. Aviso TATA-A1001 com grafias/contexto e ambas posições disponíveis, no máximo uma ocorrência por par não ordenado e ambiente lógico; não alterar identidade nem rejeitar somente por aviso, independentemente de perfil. Aviso recomendado de sombra de 05 continua. Sem reescrita automática. Análise com limite incapaz de verificar não marca integralmente válida. 

CLI: intervalo de bytes original [início,fim), linha/coluna em escalares base 1, BOM excluído, EOF intervalo vazio permitido. LSP: linha/coluna UTF-16 base 0 na versão recebida, inclusive BOM se presente conforme 09, sem confundir posições com bytes/grafemas/coluna visual. Realce editor não decide gramática.

## C04 — Tipos, falha e predicados estruturais (DEC-211)

Base: DEC-31–50, 66, 74, 117, 159–160, 169–176, 185.
- falha: armazenável, sem argumentos de tipo, selada e imutável por valor, membros somente leitura. Pode integrar lista, tupla, registro, opcional e valor de mapa; variável mutável nova admite reatribuição de falha válida, binder de captura é imutável e não constante. Sem construtor de autor/cast/descida nominal/ausência como falha; fatal não é valor capturável. Layout 32/8 e scanner da 08. Não chave, constante, seletor escolher, ordenável ou layout compacto.
- Sete membros e ordem: código:texto, mensagem:texto, arquivo:texto, linha:natural32, coluna:natural32, suprimidas:natural64, primeira_secundária:opcional[texto]. Igualdade pelos sete valores lógicos, não bytes/índice de tabela. Origem desconhecida arquivo vazio e linha/coluna zero. Saturação do contador. Código e secundária presente TATA-Fnnnn.
- intervalo[T] tem formato e igualdade de descritor de 04, armazenável, não constante/chave/ordenável/compacto. Imutabilidade não garante elegibilidade a constante.
- Após validar aridades, tipos concretos, tamanho inline e expansão finita: igualdade de compostos do mesmo tipo se todos os componentes pertinentes admitem; escalares armazenáveis, falha, intervalo e referências por identidade são comparáveis por igualdade. Opção comparada com ausente literal testa somente etiqueta. Formatáveis: escalares armazenáveis, intervalo, falha e compostos de componentes formatáveis. Nenhuma classe/interface é formatável por si, nem opcional[Classe] mesmo ausente. Constantes: escalares armazenáveis, texto e opções/tuplas/registros de tipos recursivamente elegíveis; excluir lista/mapa, referência, falha, intervalo e vazio, ainda que opção ausente. Chaves só inteiros/naturais, booleano, caractere e texto.
- Percorrer grafo de tipos instanciados canônicos para predicados, não só nome textual; tipo recursivo válido via lista/mapa não é rejeitado só por ciclo: igualdade/formatabilidade falham se qualquer folha alcançável for inadmissível. Visita finita com estados e propagação, após validade estrutural; não aceitar ciclo inline/expansão polimórfica crescente. Snapshot/COW deve manter grafo de componentes exclusivamente por valor acíclico: alteração com aquisição de versão antiga não pode criar autoaresta da versão nova. Referências com ciclos são terminais por identidade (e excluem formato), não percorrer campos. Percurso de valores finitos profundamente aninhados com frames/filas e orçamento verificados; não stack overflow descontrolado. Invariante impossível -> I0801, não igualdade fictícia.

## C05 — Códigos públicos e exibição (DEC-212)

Base: DEC-14, 49, 52–53, 169–176, 185, 200. Forma pública de código TATA-Edddd, TATA-Fdddd, TATA-Idddd ou TATA-Adddd (quatro dígitos ASCII). Abreviações E/F/I/A das tabelas/modelos têm mesma identidade, não valor textual. mostrar(erro.código) após lançar texto imprime TATA-F0804. Status ABI é inteiro dos dígitos de F (F0301 = 301, F0901 = 901; 0 sucesso), não status de processo ou tag de E/I. Não fabricar códigos, inclusive F0805 inexistente.

Registro: exibir nome simples declarado, sem alias, módulo, argumentos de tipo; ex.: Caixa(conteúdo: 42), marcador Marca(). Nome de exibição não altera identidade nominal e não é serialização. 
falha: formato de composto fixo, campos na ordem C04, mesmo escape de 04 §2.2, aspas para texto aninhado, mesmo sozinho. Exemplo ilustrativo de origem:
 
~~~text
falha(código: "TATA-F0804", mensagem: "problema", arquivo: "principal.tata", linha: 1, coluna: 1, suprimidas: 0, primeira_secundária: ausente)
~~~

Texto isolado continua bruto; diagnóstico do compilador/runtime stderr escapa controles. Sem conversão texto(falha)/texto(Classe), método de impressão implícito ou exibição de endereço. Status da CLI 0–4, executar 0–3 ou 64/65/69/70/71 conforme 08/09; não confundir com ABI. 

## C06 — Constantes e inicializadores (DEC-213)

Base: DEC-40, 47, 88, 93, 97–98, 104–107. Padrão de campo de **registro** é expressão constante de compilação, campo de tipo elegível a constante (mesmo opção ausente), sufixo de padrões. Verificar cada declaração/instância genérica inclusive padrão não usado. Campo não elegível permitido se não exigir padrão constante. Padrão inválido E0310, F em avaliação constante obrigatória -> E com F causal. Constante de classe da compilação é independente de instância/parâmetro genérico.

Inicializador de **campo de instância de classe** é construção pura de 06, pode criar listas/mapas/opções/compostos permitidos por instância, sem exigir sufixo. Tipos/pureza verificados mesmo inalcançável; se expressão bem tipada falha em domínio quando executada, é F de construção (não avaliação constante). Ordem base/padrões/corpo. Sem receptor, parâmetro, efeito externo ou função arbitrária em padrão. Não inventar zero/ausência. Manter DAG de constantes/padrões constantes; construir campos de classe após constantes resolvidas e computar efeitos próprios, não introduzir estado de instância no DAG constante.

## C07 — Resumos de falha e biblioteca (DEC-214)

Base: DEC-49, 142–143, 169–176, 185–192. Recuperáveis: F0301–08, F0401–07, F0804, F0806, F0901–06. Fatais controladas: F0801–03. I0801 e externo separados. Adicionar seis F09 ao conjunto REC da Etapa 08 e a disciplina 07. Capturar biblioteca como recuperável; não converter arbitrariamente a ausente. Operação de tentativa representa só a condição prevista, não falha anterior de argumento/transporte.

Conjuntos conservadores por operação e site: receptor/argumentos, conversões, reservas, aquisições, ingresso/frame, corpo e retorno. Incluir F0806 ao preparar seed do primeiro mapa não vazio que a necessita (inclusive inicializador puro de classe), F0802 no ingresso, F0803 em aquisição/adaptação conforme 08. Catálogo 09 de corpo não enumera todo custo do caller. Efeitos por SCC/ponto fixo, desconhecido residual não é vazio.

Sob erros.tratamento=explícito, capturar cobre somente protegido e saídas de chamadas nele, não próprio handler/finalmente; finalmente só não reconhece. Lançamento explícito reconhece a falha lançada, **não** falhas de avaliar argumento. Sub-região propagar/automático ou prova admissível reconhece sua origem; caller reconhece saídas de callee, sem alterar obrigação na definição. Residual recuperável/indeterminado sem cobertura -> E0708. Fatais sempre terminal separado, registrados; explícito não os declara impossíveis. Regras estáticas mesmo em código inalcançável; falha de operação não avaliada não é observável. Prova conservadora necessária para afastar efeito, não hipótese de ambiente.

## C08 — Fluxo, vida e publicação (DEC-215)

Base: DEC-58–70, 75–77, 105–107, 151–168, 172–175. Lugar/receptor antes de RHS/args, identidade e reservas lógicas, re-resolver lugar/validar antes de commit. Conflito de alias F0407 antes de escrita invalidante; permitir mutação de parte distinta que preserve lugar conforme 08, não lock indiscriminado. Snapshots por valor, sem endereços expostos.
- finalmente executa em N/R/P/C/F, não X fatal; cleanup interno de slots ativos sempre (salvo corrupção/abrupto externo). F secundária combina preservando primária e contador saturado; X prevalece. Resultado adquirido antes de finally, não reavaliar; referências conservam identidade. R/P/C saindo do finally E0804, destinos internos permitidos.
- CFG must de construção recebe interseção de rotas F que chegam ao handler. Publicar objeto somente completo, sem escape pendente, falha não desfaz efeito externo. Função de valor sem rota N até fim pode ter R/F/X; não exigir retorno fictício após lançar, mas rota N sem valor E0503. Topo da entrada não admite retornar (E0408). 
- Guardas/canais explícitos não usar AV/SEH/stack overflow real como recuperação. Oráculos anteriores de descritores de canal/reserva não são análise integral de CFG.


## C09 — Detalhar e projeção semântica (DEC-216)

Base: DEC-06, 09, 125–150, 174–179, 185, 199–200. 11 chaves fechadas de 07, cabeçalho estático não avaliado. Raiz: desenvolvimento/default equilibrada, lançamento velocidade, outros controles automático (07/09). automático em filho restaura raiz, não pai. Escopo comum mesmo sem incidência. Exigência impossível -> E070x/E0801 pertinente, nunca fallback oculto. Metadados de origem sobrevivem especialização/inlining.
 
Contrato de inspeção integral v1: `tata inspecionar ... --fase semantica --formato json` mantém campos de 07, incluindo versão_formato string "1", versão_especificação "1.0.0", versão_compilador, alvo "windows-x64", perfil (nome CLI desenvolvimento ou lancamento; raiz de otimização nos metadados), fase "semantica", estado "analisado" para análise integral aceita, semântica_completa true, propriedade semântica (sequência canônica de nós/operadores lógicos integrais) e digest_semântico. Relatório parcial/rejeitado não marca completo. Vocabulário dos nós versionado pelo compilador, identidade estável de módulo/rotina/instância; incluir operação, tipos, valores, operandos, destinos, efeitos, CFG/escopos/limpeza/reservas e ordem observável, sem endereços/posições/grafia de alias, alocação/estratégia física/metadata de origem no conteúdo semântico. Ordem de módulos/rotinas/instâncias por identidade canônica, nós em ordem lógica determinística. Não apagar escopos reais.
 
Canonizar semântica: inteiros exatos JSON, booleano/null/texto/arrays/objetos; bits de decimal em string hex da largura canônica, não número JSON arredondado. Sem floats JSON/NaN. Chaves dos objetos ordenadas por sequência escalar, arrays mantêm ordem, separadores compactos ',' e ':', UTF-8 estrito, escapes mínimos JSON (hex minúsculo quando necessário); SHA-256 **sem LF terminal**. É distinto do manifesto/trava 09 (LF terminal). Hash não prova igualdade isoladamente. Comparar projeção estrutural e digest recomputado, depois execução/saídas nos perfis suportados, mesmos nomes lógicos/contextos/escopos, ambiente equivalente. Tipo escolhido explicitamente diferente pode mudar semântica; planos físicos/consumo/tempo/falha de exaustão dependem do plano/ambiente conforme 08. Não mascarar F/I, modificar falha determinística ou eliminar efeito. Vista plano/otimizada deve refletir estado/provas reais, não digest de fixture. Cache de artefato inclui plano/versões/ABI/kit conforme 07.

## C10 — Diagnósticos estruturados (DEC-217)

Base: DEC-14, 15, 49, 150, 169, 200–202. Fixar envelope mínimo v1 de --diagnosticos json em comandos não protocolo: stderr exatamente um objeto UTF-8 (LF final facultativo), sem chaves repetidas. Exemplo ilustrativo (posições não medição):

~~~json
{
  "versão": 1,
  "diagnósticos": [
    {
      "código": "TATA-E0304",
      "severidade": "erro",
      "fase": "tipos",
      "mensagem": "O literal 128 não cabe em inteiro8.",
      "origem": {
        "arquivo": "principal.tata",
        "byte_início": 18,
        "byte_fim": 21,
        "linha": 1,
        "coluna": 19
      },
      "notas": ["Use um tipo de maior faixa se isso for intencional."]
    }
  ]
}
~~~

Na fonte real usar C03 e caminho lógico relativo com /; origem null quando inaplicável, linha/coluna 0 se não determináveis, bytes não negativos ou ambos null quando indisponíveis; fim >= início. Fases ASCII: lexico, sintaxe, nomes, tipos, fluxo, detalhamento, memoria, ir, backend, vinculo, projeto, pacotes, ferramentas, ambiente. Severidade erro|aviso|nota, mensagem PT-BR, notas array de strings. Campos mínimos obrigatórios, extensões versionadas. Sucesso com lista vazia ou avisos, nunca sucesso com erro. Códigos esperados, posição e causa, não congelar redação de mensagem; não substituir erro específico de fonte por E0909 genérico. Formato humano prefixo TATA-, diagnóstico de runtime de F não tratada em stderr começa por "erro [TATA-Fdddd]:" quando emissão possível; I usa TATA-I. Preservar status mesmo se erro na emissão; F recuperada não gera stderr automático. Escapar controles em diagnóstico. Protocolos LSP/DAP conservam framing próprio. Testes de execução capturam bytes UTF-8 redirecionados e LF lógico; não exigir aparência de terminal.

## C11 — Limites, segurança e caminhos (DEC-218)

Base: DEC-08, 90, 157, 163–164, 184, 189–198, 201–204. Separar caminho de programa (não sandbox, acesso local autorizado pelo SO) de caminho do compilador/kit/pacote (raiz/prefixo, .tata, identidade física e política exata). Hash não é autenticação/procedência/licença; staging/cache sem scripts, fail closed em reparse/TOCTOU, manifesto/trava sem promessa atômica dupla, recuperação, esquema JSON tipado. Manifesto/trava JSON canônico com LF (09); sem alterar automaticamente pin/versão. Nenhuma rede/execução na instalação/restauração. Arquivos de programa: criação exclusiva, sobrescrita explícita não transacional. 

Limites de ferramenta: análise/lexer/parser/literais/constante/templates devem ter orçamento explícito/checked e rejeição controlada, prevenindo overflow/estouro interno e fontes patológicas. TATA-E1001 para exceder orçamento documentado de análise/avaliação/especialização (status 1; não F runtime); E0801/E070x específicos de plano/representação; E0912 recusa física/ambiente, status 3. Fixar e publicar limites restantes na implementação por versão/alvo, com testes de fronteira e justificativa; 01–09 já fixaram vários e não são reduzidos. Não promover tipo nem aceitar análise parcial por limite. Não prometer compilar toda entrada finita em recursos finitos nem permitir crash. Gates Windows 11 x64, ABI/unwind/pilha/TOCTOU e instalação offline bloqueadores reais. Sem FFI pública, ponteiro, concorrência exposta ou modo inseguro.

## C12 — Escopo e evolução (DEC-219)

Base: DEC-01–14, 179–180, 181–207. Edição de linguagem 1.0 especificada não é release de compilador. Código aberto obrigatório no lançamento, MIT própria continua proposta até decisão/auditoria; não afirmar redistribuição auditada. Núcleo, 7 módulos essenciais/120 assinaturas/5 registros/2 constantes, CLI, pacotes e ferramentas locais conforme 09. VS Code opcional; validar se oferecido. Depurador completo alvo proposto 1.1, bancos, redes, GUI, jogos, áudio e extensões fora da 1.0. Ideia futura não normativa de biblioteca visual declarativa, com árvore de elementos/layout/estilos em português e backend gráfico compartilhado da etapa 09 (separação estrutura/aparência sem exigir navegador embutido ou outro dialeto). Não aprovar nova API nem incluir linguagem de GUI na 1.0 sem revisão posterior.

## C13 — Evidência e conformidade (DEC-220)

Base: DEC-30, 50, 70, 94, 124, 150, 180, 207. Preservar artefatos/hashes; regressões reexecutadas, novos casos e rastreabilidade de requisitos/decisões. Separar sintaxe, oráculo de descritores, execução nativa de protótipo isolado, futuro compilador/end-to-end. Adaptadores novos podem integrar catálogos antigos (REC de 08 + F09), sem mudar arquivos históricos. Testar erro estático, saída/status/bytes, efeitos, falha recuperável e fatal por injeção controlada futura, ciclo/ABI/vida/inicialização, verificação pós-passes, Windows/Unicode16, ferramentas e offline. Nenhuma falsa medição ou prova nativa. Não apagar teste para aprovar. MET-01–11 e cargas B01–B10 preservadas; medir com referências equivalentes e binários reais.

## C14 — Encerramento da etapa (DEC-221)

Base: requisitos da Etapa 10, DEC-13/179/180/206. Entregar especificação consolidada, gramática versionada, catálogo, registro das 207 decisões anteriores + DEC-208–221, matriz de conformidade, riscos, exemplos oficiais e plano de implementação. Encerrar apenas projeto documental da linguagem; solicitação da Etapa 10 não autoriza iniciar compilador. Mudança futura semântica/gramática/metas exige versão, justificativa, impacto/testes e aprovação do responsável.



---

# Parte B — Contratos técnicos

## S01 — Identidade, princípios e arquitetura

**Origem:** Tata_Etapa_01_Especificacao_v0.1.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S01.1. Identidade e propósito

A Tatá é uma linguagem de propósito geral com tipagem estática, inferência de tipos, programação estruturada e orientação a objetos opcional. Seu idioma de autoria é o português brasileiro. Está destinada tanto ao aprendizado de programação quanto ao desenvolvimento de aplicações nativas profissionais.

| Elemento | Definição de referência |
|---|---|
| Nome público | Tatá |
| Forma técnica do nome | `tata`, sem acento em nomes de ferramentas e arquivos de distribuição |
| Extensão canônica do código-fonte | `.tata` (ex.: `programa.tata`) |
| Codificação do código-fonte | UTF-8; regras lexicais de Unicode, normalização e acentos na Etapa 02 |
| Compilador / comando planejado | `tata.exe` / `tata` |
| Arquivo executável de saída inicial | PE32+ x64, extensão `.exe` |
| Plataforma alvo | Windows x64; Windows 11 x64 como alvo inicial de validação; investigar compatibilidade com Windows 10 x64 sem declará-la validada |
| Modelo de execução | Compilação antecipada (AOT) para código de máquina; sem interpretação obrigatória, JIT ou máquina virtual |
| Licença proposta | MIT para o código autoral da Tatá; sujeita à aprovação e revisão separada das licenças de componentes redistribuídos |
| Português brasileiro | Palavras-chave, biblioteca pública própria, comandos de ferramentas, diagnósticos e documentação; sem palavras-chave inglesas alternativas |
| Distribuição | Código aberto; distribuição e funcionamento offline após obtenção do kit |

Os símbolos matemáticos, formatos de intercâmbio, nomes de APIs do sistema operacional, nomes escolhidos pelo usuário e identificadores técnicos externos não são palavras-chave da Tatá. Eles não precisam ser traduzidos para que a linguagem tenha identidade PT-BR. A extensão sem acento facilita o uso de ferramentas e nomes de arquivo; a marca permanece Tatá.

### S01.2. Princípios e requisitos fundamentais

Os requisitos abaixo são normativos para o projeto: **DEVE** indica condição para a versão estável; **DEVERIA** indica meta que exige justificativa documentada caso não se concretize; **PODE** indica uma possibilidade de implementação. O cumprimento ainda não foi demonstrado.

| ID | Requisito de projeto |
|---|---|
| REQ-01 | A sintaxe DEVE privilegiar legibilidade e reduzir cerimônia, sem tornar a tipagem dinâmica ou aceitar operações ambíguas. |
| REQ-02 | A linguagem DEVE ser estaticamente tipada, com inferência sempre que a escolha seja inequívoca sob regras especificadas. Ambiguidades exigem esclarecimento no código. |
| REQ-03 | Programas simples DEVEM dispensar declaração explícita de função principal, classe ou tipo de variável sempre que inferível. |
| REQ-04 | Código em PT-BR DEVE poder ser escrito com acentos. Diagnósticos, ferramentas públicas e material próprio DEVEM ser em PT-BR. |
| REQ-05 | A Tatá DEVE oferecer programação procedural e orientação a objetos nativa e opcional, além de abstração e reutilização de código. |
| REQ-06 | Código seguro DEVE prevenir acessos fora de limites, referências inválidas, leitura não inicializada, uso após liberação e dupla liberação. As operações não demonstradas seguras estaticamente DEVEM ser verificadas ou rejeitadas por regra explícita. |
| REQ-07 | O comando `detalhar` DEVE tornar escolhas automáticas configuráveis dentro das regras de segurança, utilizando o mesmo modelo semântico do código comum. |
| REQ-08 | O compilador DEVE poder expor decisões implícitas e operações inseridas de maneira rastreável ao código-fonte. |
| REQ-09 | A versão inicial DEVE gerar executáveis nativos Windows x64, sem exigir máquina virtual nem a instalação do compilador para executá-los. |
| REQ-10 | Um kit de compilação e a biblioteca padrão essencial DEVEM funcionar sem acesso à internet. Dependências essenciais DEVEM estar disponíveis localmente. |
| REQ-11 | O projeto DEVE publicar código-fonte sob licença aberta e registrar licenças, versões e dependências de terceiros. |
| REQ-12 | O desempenho DEVERIA se aproximar de C e C++ em tarefas equivalentes, conforme protocolo e metas da seção 7. Não é uma promessa de superioridade universal. |
| REQ-13 | Otimizações DEVEM preservar a semântica observável e as verificações de segurança necessárias; não é permitido sacrificar segurança silenciosamente por velocidade. |
| REQ-14 | Erros DEVEM apresentar mensagem em português, código estável de diagnóstico, localização no arquivo, motivo e, quando viável, sugestão de correção. |
| REQ-15 | A biblioteca padrão e o runtime DEVEM ser modulares para reduzir custos de execução e dependências desnecessárias. |

#### Filosofia

1. **Simplicidade:** manter simples o caminho mais comum, deixando detalhes disponíveis quando úteis.
2. **Desempenho:** tornar o custo das abstrações previsível e não incluir serviços não utilizados.
3. **Segurança:** tornar operações inválidas impossíveis, rejeitadas ou detectadas antes do acesso.
4. **Flexibilidade:** controles avançados explícitos e verificáveis reduzem a necessidade de trocar de linguagem.
5. **Previsibilidade:** não introduzir conversões, cópias, inicializações ou efeitos ocultos arbitrários.
6. **Independência:** trabalhar offline e produzir artefatos executáveis independentes das ferramentas de desenvolvimento.

**Prioridade em caso de conflito:** correção semântica e segurança > simplicidade e previsibilidade > desempenho medido > conveniências. Quando uma otimização não puder preservar a segurança, manter a verificação. Não esconder o problema com um perfil "rápido e inseguro".

### S01.3. Paradigmas

| Paradigma | Situação na versão 1.0 | Direção |
|---|---|---|
| Imperativo e estruturado | Essencial | Sequência, seleção e repetição; instruções expressivas em português. |
| Procedural | Essencial | Funções, parâmetros, retornos, escopo e módulos. |
| Orientado a objetos | Essencial, opcional ao autor | Classes, instâncias, identidade de objeto, métodos, construtores, encapsulamento, herança simples entre classes, interfaces, abstração, polimorfismo e composição. |
| Genérico | Essencial | Abstrações parametrizadas por tipos, verificadas estaticamente; a forma de especialização será definida nas etapas posteriores. |
| Funcional | Parcial | Uso de constantes, transformações por funções e composição; sem exigência de pureza formal, avaliação preguiçosa ou fechamento léxico avançado nesta versão. |
| Concorrente/paralelo | Futuro | Não incluir primitivas públicas de threads, memória compartilhada ou execução assíncrona em 1.0; reservar a evolução segura do modelo de propriedade. |

Classes não são necessárias para escrever funções ou iniciar um programa. O estilo procedural e o orientado a objetos utilizam o mesmo sistema de tipos, os mesmos módulos e as mesmas garantias.

#### Programa de referência conceitual

```text
nome = ler("Qual é o seu nome?")
mostrar("Olá, ", nome)
```

O exemplo expressa a intenção de entrada/saída em português, inferência e ausência de `main` explícito. Não é código compilado nem assinatura normativa de `ler` ou `mostrar`. A Etapa 02 estabelecerá a escrita; as Etapas 03–04, os tipos e o comportamento de erros de entrada/saída.

Haverá uma unidade de entrada escolhida para cada executável. Instruções de nível superior dessa unidade representam o corpo da função de entrada gerada internamente. Outros módulos não iniciam programas próprios nem executam efeitos de topo apenas por serem importados; inicialização necessária, módulos e escopo serão detalhados na Etapa 05. O driver do compilador e o runtime cuidarão do ponto de entrada nativo e do código de saída.

### S01.4. Arquitetura da implementação de referência

#### S01.4.1 Escolha de tecnologia

**DEC-05:** utilizar Rust na implementação do compilador. A Tatá não herdará a sintaxe, a semântica nem o sistema de tipos de Rust; o compilador é um programa escrito em outra linguagem. A escolha reduz a exposição do próprio compilador a erros de memória em relação a uma implementação que dependa amplamente de gerenciamento manual. I/O, fronteiras nativas e qualquer bloco internamente inseguro exigirão revisão.

**DEC-06:** adotar LLVM como único backend nativo inicial e o LLD para a vinculação Windows. A recomendação inicial é emitir LLVM IR a partir de uma representação própria e usar uma distribuição fixada e reduzida do conjunto de ferramentas LLVM (otimizador, `llc` e `lld-link`). A interface exata e as versões serão fixadas ao iniciar o plano do compilador, com prova de funcionamento offline antes de consolidar a distribuição.

| Alternativa | Benefícios | Motivo da decisão |
|---|---|---|
| Backend LLVM (selecionado) | Reúso de geração e otimização nativas; acesso ao código intermediário | Foco em correção semântica e segurança da Tatá; uma infraestrutura de geração. Custo: tamanho do kit e dependência de versões. |
| Transpilar para C | Caminho alternativo relativamente direto para compilação | Não será um segundo backend em 1.0. Exigiria traduzir cuidadosamente verificações, tipos e semântica para evitar comportamentos indefinidos em C. |
| Gerador x64 próprio | Controle total e potencial de kit menor | Custo elevado para seleção de instruções, registradores, ABI, depuração e otimização; evitar nesta primeira versão. |
| Interpretador ou VM | Pode simplificar prototipagem | Não atende como destino de distribuição principal ao requisito de código nativo sem VM. |

A presença de LLVM e Rust no desenvolvimento não implica a inclusão dessas ferramentas no executável de um usuário. Rust será usado no compilador e, quando apropriado, em partes nativas do runtime, sem exigir uma instalação Rust no computador que só executa a aplicação.

#### S01.4.2 Pipeline

```mermaid
flowchart TD
    A[Arquivo .tata em UTF-8] --> B[Análise léxica e sintática]
    B --> C[AST com posições de origem]
    C --> D[Resolução de nomes e políticas de detalhamento]
    D --> E[Inferência e verificação de tipos]
    E --> F[Tatá IR tipada e normalizada]
    F --> G[Análise de segurança e materialização de verificações]
    G --> H[Tatá IR verificada]
    H --> I[Transformações semânticas legais]
    I --> J[LLVM IR e otimizações de backend]
    J --> K[Objetos COFF x64]
    K --> L[LLD + runtime e biblioteca usados]
    L --> M[Executável .exe]
    F --> N[Inspeção dos tipos e decisões]
    H --> N
    I --> N
```

| Componente | Responsabilidade e limite |
|---|---|
| Driver e diagnósticos | Selecionar entrada, alvo, perfil e dependências locais; rastrear posições e erros. Não depende de servidor. |
| Frontend | Ler texto, formar tokens e AST, identificar declarações, expressões e instruções. Não gera código de máquina. |
| Análise semântica | Resolver módulos/nomes, aplicar políticas vigentes de `detalhar`, inferir tipos e verificar seus usos. As instruções seguem uma única linguagem. |
| Tatá IR (representação intermediária Tatá) | Modelo tipado de valores, operações, fluxos de controle, chamadas, recursos e representações explícitas. Elimina diferenças superficiais da escrita, mantém posições e razões das decisões para inspeção. |
| Segurança | Verificar propriedade, inicialização, validade de referências, operações numéricas e limites conforme a especificação; materializar verificações dinâmicas quando exigidas. Entrada inválida não prossegue à geração. |
| Otimizações | Remover redundâncias apenas quando houver justificativa semântica. Preserva ordem observável de efeitos e erros definidos; aplica verificações/otimizações no perfil de lançamento e de depuração conforme as mesmas regras. |
| Backend | Converter somente IR verificada em LLVM IR, executar otimizações legais e gerar objetos COFF para a ABI Windows x64. Não delegar a segurança da linguagem ao LLVM. |
| Vinculador e runtime | Gerar PE32+ x64; vincular apenas rotinas necessárias de inicialização, falhas definidas, recursos e biblioteca. Utilizar apenas dependências permitidas do sistema ou componentes privados entregues legalmente. |
| Ferramenta de inspeção | Expor estados selecionados da Tatá IR, decisões inferidas e justificativas das verificações e otimizações rastreáveis ao texto. Não constitui outro modo de execução. |

**Regras estruturais.** A AST preserva a escrita e locais de origem; a Tatá IR é a fronteira semântica comum; a LLVM IR é uma representação de backend, e não a especificação da Tatá. Perfis diferentes produzem resultados observáveis equivalentes para entradas e ambientes equivalentes, respeitando efeitos e falhas definidos. Variações de recursos, tempo e comportamento especificado como dependente do ambiente devem ser documentadas. Erros do compilador não devem gerar executáveis aparentemente válidos.

#### S01.4.3 Alvo nativo e distribuição offline

- Alvo inicial: ABI Windows x64 e conjunto de instruções x86-64 básico compatível com a plataforma; evitar exigir AVX ou extensões opcionais sem declará-las no alvo.
- Kit de distribuição: compilador, ferramentas nativas necessárias, runtime, biblioteca essencial, documentação PT-BR, licenças e arquivos de apoio redistribuíveis. A instalação de uso final deve dispensar downloads automáticos, Visual Studio, SDK externo e outras instalações separadas.
- Fixar versões do toolchain e manter manifesto de licenças, dependências e hashes; preparar dependências de desenvolvimento localmente para builds sem rede. O método exato de provisão das bibliotecas de importação e da inicialização do processo é um bloqueador técnico de distribuição a validar.
- Executáveis fundamentais devem conter as rotinas próprias necessárias e poder usar as DLLs do sistema previstas no alvo. Se houver um componente privado indispensável, deve ser distribuído junto ao executável e contabilizado nas metas de tamanho; o objetivo para programas básicos é um único `.exe` sem DLL privada exigida.
- O compilador e os programas não terão telemetria nem acesso à rede obrigatório. A biblioteca de rede, quando implementada, será uma capacidade explícita da aplicação, não um requisito para compilar.
- Linux, macOS, ARM64 e outras ABIs são possíveis evoluções por meio do mesmo frontend/IR. Não constituem plataformas suportadas no lançamento inicial.

### S01.5. Segurança, memória e valores — invariantes de arquitetura

A Etapa 08 decidirá o mecanismo de gerenciamento em detalhe comparando estratégias, seus custos, tempos de vida e política de ciclos. A Etapa 01 fixa apenas os invariantes e a direção de arquitetura:

- Distinguir valores, recursos proprietários e referências controladas com validade rastreável na Tatá IR. O compilador resolve automaticamente escolhas que sejam seguras e inequívocas.
- Priorizar valores diretos e gerenciamento por propriedade, com liberação determinística de recursos de posse exclusiva. Não exigir um coletor global obrigatório para todo programa.
- Identidade de objetos compartilhados exige política precisa de compartilhamento, mutabilidade, duração e descarte; contagem de referências, coleta, arenas ou combinações ainda serão avaliadas na Etapa 08. A presença de classes não torna todos os valores objetos de heap.
- A segurança deve permanecer válida após movimentos e cópias, chamadas, retornos, saídas antecipadas e falhas. Não permitir liberar o mesmo recurso duas vezes nem acessar memória após seu tempo de vida.
- Valores ausentes e referências inválidas não podem ser tratados silenciosamente como um valor do tipo comum; o modelo será especificado nas Etapas 03 e 08.
- Aritmética inteira com risco de estouro, divisão por zero, indexação e conversões potencialmente inválidas exigem semântica definida. A regra inicial é detectar, rejeitar ou tratar a falha de maneira definida, nunca produzir comportamento indefinido. A Etapa 03 especificará tipos e as regras exatas.
- Separar falhas de segurança, erros recuperáveis (por exemplo, I/O) e exaustão de recursos. O mecanismo de erros/exceções será fechado na Etapa 08; não presumir que toda operação de I/O sempre tem sucesso.
- Ponteiros irrestritos, leitura de memória não inicializada, desalocação manual arbitrária, conversões de ponteiros e chamadas estrangeiras inseguras pelo código do usuário não pertencem à 1.0. Integrações internas com o SO ou bibliotecas nativas ficam em uma fronteira auditada e não são automaticamente seguras.
- A análise estática pode evitar verificações dinâmicas quando comprovar que são desnecessárias. Sem prova suficiente, a checagem permanece. Nunca remover segurança somente por selecionar um perfil de desempenho.

Segurança de memória é uma propriedade da especificação mais a correção do compilador/runtime e de suas dependências confiáveis. Não é uma garantia de ausência de erros de lógica, vazamentos, lentidão, falhas do sistema ou vulnerabilidades. Vazamentos e gerenciamento de ciclos são demandas adicionais que deverão ser enfrentadas na Etapa 08.

#### Diagnósticos de referência

Formato pretendido (não uma saída de compilador real):

```text
erro [TATA-E0000]: operação incompatível com o tipo do valor
  arquivo: exemplo.tata, linha 4, coluna 9
  motivo: o valor não satisfaz o tipo exigido pela operação
  sugestão: use uma conversão explícita válida ou corrija o tipo
```

Cada diagnóstico deve identificar a operação problemática, evitando jargão sem explicação. A lista e os códigos finais serão definidos conforme a especificação e a suíte de testes. Uma sugestão de conversão jamais deve recomendar uma transformação insegura.

### S01.6. Detalhamento progressivo como requisito de arquitetura

`detalhar` é uma construção da **compilação**, e não um seletor de interpretador, dialeto, linguagem intermediária alternativa ou estado global em tempo de execução.

| Categoria | Automático | Detalhamento permitido (conceitual) |
|---|---|---|
| Tipo | Inferência pelas regras da linguagem | Especificar um tipo válido; exigir que a expressão satisfaça esse tipo. |
| Memória | Escolha segura de armazenamento, duração e forma de transferência | Requerer representação ou estratégia suportada, desde que o compilador possa garantir os tempos de vida e a segurança. |
| Erros | Aplicação das regras de erro do contexto | Explicitar tratamento/propagação previstos na linguagem, sem ocultar falhas de segurança. |
| Dados | Representação conforme o tipo e o alvo | Escolher representação suportada e seus limites, quando houver contrato especificado. |
| Otimização | Perfil de compilação e análises padrão | Solicitar otimizações legais, com informação sobre custo e aplicabilidade; não desligar verificações obrigatórias. |

#### S01.6.1 Regra de equivalência (DEC-09)

Dada uma operação em código simples com uma escolha automática A, o código que explicita a mesma escolha A deve produzir a mesma semântica e normalizar para a mesma Tatá IR semântica, desconsiderando posições de origem e metadados de inspeção. A forma detalhada não introduz uma sobrecarga pelo mero fato de estar anotada.

Uma escolha explícita diferente B pode alterar o conjunto de valores representáveis, o tratamento explícito de um erro, o custo de armazenamento ou outra propriedade permitida pelo contrato da linguagem. Não precisa produzir o mesmo resultado da escolha A quando a opção muda deliberadamente o significado. Ambas continuam submetidas ao mesmo sistema de tipos, regras de segurança e IR. Não há um modo "automático com regras de linguagem diferentes".

Políticas de detalhe têm escopo estático, composição determinística e precedência a formalizar na Etapa 07. Opções desconhecidas, contraditórias ou não suportadas são erros claros; não há substituição silenciosa por outra escolha que altere o contrato solicitado. Se uma otimização for apenas uma preferência, a impossibilidade de aplicá-la deve ser documentável ou inspecionável; um requisito estrito que não puder ser satisfeito é erro. A Etapa 07 fixará essa distinção e a sintaxe.

#### S01.6.2 Inspeção conceitual

Interface proposta, **ainda não implementada**: `tata inspecionar programa.tata`.

O relatório de inspeção deverá exibir, com origem no código:

- tipos inferidos, literais e conversões;
- decisões de representação de dados e armazenamento;
- cópias, movimentos, empréstimos e duração/liberação conforme o modelo de memória;
- chamadas resolvidas, tratamento/propagação de erros e rotinas implícitas;
- verificações exigidas e quais foram preservadas ou eliminadas por prova;
- políticas de `detalhar` resolvidas, suas origens e conflitos;
- transformações de otimização relevantes, diferenciando o que é efetivamente gerado do que é apenas intenção.

Exemplo abstrato de equivalência, sem fixar regras da Etapa 03:

```text
forma simples: declarar quantidade = 3
forma explícita: declarar quantidade de tipo T = 3
  (T é exatamente o tipo que a inferência escolheu)

Tatá IR semântica comum:
  quantidade : T = literal(T, 3)
```

Não haverá dois analisadores independentes, duas IRs semânticas ou um runtime separado para `detalhar`. Os relatórios são produtos auxiliares do processo normal de compilação, com representação legível em português e possibilidade futura de saída estruturada.

### S01.7. Metas mensuráveis — proposta, sem resultados experimentais

Os números a seguir são **alvos de engenharia**, e não medições ou garantias. O foco "próximo de C/C++" é testável para uma suíte representativa e não equivale à afirmação de que a Tatá sempre terá a mesma velocidade de qualquer código C ou C++.

| ID | Métrica | Meta de referência para Tatá 1.0 |
|---|---|---|
| MET-01 | Tempo de execução de tarefas computacionais | Média geométrica das razões Tatá/referência nativa equivalente ≤ 1,30; nenhum caso > 1,75. |
| MET-02 | Pico de memória privada de tarefas representativas com carga de dados ≥ 16 MiB | Média geométrica das razões ≤ 1,50; nenhum caso > 2,00. |
| MET-03 | Tamanho de programa mínimo de saída de texto, perfil lançamento | ≤ 2 MiB de exe e componentes privados necessários somados; excluir símbolos de depuração separados e DLLs já integrantes do SO suportado. |
| MET-04 | Memória do mesmo programa mínimo | Pico de memória privada do processo ≤ 16 MiB. |
| MET-05 | Tempo de partida e término do programa mínimo | Percentil 95 ≤ 100 ms em lançamentos de processo separados, ambiente aquecido, saída capturada. |
| MET-06 | Tempo de compilação completa, sem cache de artefatos, de uma fonte representativa com 1.000 linhas lógicas | Percentil 95 ≤ 3 s em perfil de desenvolvimento, incluindo inicialização, análise, geração e vinculação, com ferramentas já instaladas. |
| MET-07 | Memória da compilação do programa representativo | Pico agregado de memória privada dos processos do compilador/backend/vinculador ≤ 512 MiB, registrando o método de amostragem. |
| MET-08 | Tamanho do kit offline essencial instalado | Meta inicial ≤ 250 MiB, contabilizando as ferramentas, biblioteca, runtime, documentação e componentes privados essenciais, sem pacotes opcionais. |
| MET-09 | Conformidade semântica e memória | 100% dos testes obrigatórios da suíte versionada aprovados; nenhuma falha de memória conhecida nos recursos suportados. Remover um recurso do escopo exige decisão explícita e revisão da especificação; não basta excluir seu teste. |
| MET-10 | Operação offline | Aprovação de todos os testes obrigatórios de instalação, compilação, inspeção e execução sem rede. |
| MET-11 | Equivalência do detalhamento | 100% dos pares simples/detalhado equivalentes na suíte: IR semântica canônica equivalente e os mesmos resultados/falhas definidos. |

Para MET-01 e MET-02, toda razão é calculada por tarefa e por configuração documentada. A média geométrica será a raiz n-ésima do produto das n razões; valores menores são melhores. A referência de cada tarefa será o menor valor mediano dentre implementações equivalentes válidas em C e C++. Isso compara com a referência equivalente mais eficiente para a métrica, não com implementações deliberadamente mais lentas.

#### S01.7.1 Protocolo experimental planejado

1. **Ambiente de referência proposto:** máquina Windows 11 x64, Intel Core i5-12400, 16 GiB de RAM e SSD NVMe. É uma configuração de teste proposta, não uma descrição da máquina do usuário. Usar a mesma máquina para ambas as linguagens; registrar hardware, versão/build do SO, armazenamento, plano de energia, ferramentas, flags, versão da Tatá, conjunto de instruções, configuração de segurança e interferências. Se outra máquina for usada, documentar a substituição antes da comparação e distinguir seus resultados.
2. **Referências:** implementar os mesmos casos em Tatá, C e C++, usando a mesma família de LLVM/Clang fixada para as referências, otimização de lançamento equivalente (ponto de partida: O2, conjunto de instruções equivalente, sem fast-math nem relaxamento inseguro). Ferramentas para benchmark não são dependências do usuário final.
3. **Equivalência:** usar os mesmos algoritmos, tamanhos e tipos de dados quando aplicáveis, entradas com seeds versionadas, limites e contratos de erros equivalentes, comportamento de memória comparável e saídas verificadas. Não comparar uma versão com validação de limites/estouros a uma que omite as mesmas garantias sem explicitar essa diferença. Uma comparação adicional com C/C++ convencional sem os mesmos contratos é permitida apenas como informativa e identificada como tal.
4. **Tarefas candidatas:** redução numérica, multiplicação matricial, ordenação, travessia e transformação de coleções, processamento de texto, operações de alocação/liberação e despacho de métodos. Usar cargas suficientes para que a medição central não seja dominada pela inicialização. Separar I/O, partida, tempo de compilação e execução em categorias.
5. **Medição:** fazer pelo menos 5 aquecimentos e 30 execuções medidas por implementação/tarefa em ordem alternada ou randomizada previamente. Cronometrar tempo de parede com relógio monotônico; registrar também tempo de CPU quando disponível. Executar em processos separados, capturar/verificar saídas e registrar falhas. Reportar mediana, P95 (método do posto mais próximo), dados brutos e variação. Medir memória privada de pico e tamanho dos artefatos com o mesmo protocolo entre alternativas; para compilação, incluir a árvore de processos.
6. **Validação:** antes de aceitar números, verificar corretude de todos os casos e se o código otimizado não foi eliminado por falta de efeito observável. Não selecionar somente casos favoráveis. Publicar fontes, insumos, comandos e relatórios.
7. **Decisão:** uma meta não atingida exige investigação e registro com diagnóstico, alternativas, custos, riscos e proposta de correção ou mudança explícita da meta. Não rebaixar alvos silenciosamente. Os portões de correção, segurança e offline não podem ser dispensados apenas por velocidade.

As fixtures, as regras finais de pontuação, ferramentas de medição e a suíte de conformidade serão desenvolvidas nas etapas previstas, em especial Etapas 08 e 10 e no plano do compilador. Nenhum benchmark foi executado nesta etapa.

### S01.8. Escopo da primeira versão estável

**Separação de versões.** A especificação documental inicia em 0.1.0; protótipos de compilador terão versões de desenvolvimento 0.x. A **Tatá 1.0** é a primeira versão estável pretendida, somente após especificação e execução das validações. Não confundir 0.1.0 deste documento com uma linguagem instalável.

#### Incluído em 1.0 — planejado

- Sintaxe em português brasileiro, codificação UTF-8, blocos legíveis e ausência de `main` explícito para programas simples.
- Tipos estáticos básicos, textos/caracteres, constantes, inferência, conversões seguras, representação explícita de ausência, coleções e tipos compostos essenciais.
- Entrada/saída de console e os comandos solicitados: `mostrar`, `ler`, `se`, `senão`, `enquanto`, `para`, `repetir`, `escolher`, `parar` e `continuar`. A lista formal de palavras reservadas será definida na Etapa 02.
- Funções, parâmetros, retornos, escopo, sobrecargas estaticamente resolvíveis, genéricos e módulos locais. Regras e limites precisarão ser especificados; não há resolução dinâmica arbitrária.
- Orientação a objetos opcional: classes, atributos, métodos, construtores, encapsulamento, herança simples de classe, implementação de interfaces, abstração, polimorfismo e composição. Dispensa herança múltipla de classes.
- `detalhar`, inspeção e diagnóstico educativo, utilizando o mesmo pipeline e um modelo de segurança de memória.
- Tratamento definido de erros e falhas, conforme a Etapa 08.
- Biblioteca padrão essencial: console, matemática, textos, coleções, arquivos/pastas e funções básicas de datas/horários; organização detalhada na Etapa 09.
- Ferramenta de linha de comando para analisar, compilar e inspecionar código; executáveis Windows x64; documentação, teste de conformidade e kit offline.
- Planejamento de gerenciador de pacotes locais, formatador, depuração e integração com VS Code na Etapa 09. As primeiras versões dessas ferramentas e sua ordem de entrega serão delimitadas lá; nenhuma é dependência para executar o programa compilado.

#### Fora de 1.0 — direção futura

- Outros sistemas operacionais, arquiteturas e formatos de saída; compilação cruzada.
- JIT/VM obrigatória, tipagem dinâmica e conversão implícita arbitrária.
- Ponteiros crus de usuário, aritmética de ponteiros, desalocação arbitrária, FFI pública insegura e desativação de segurança por `detalhar`.
- Concorrência pública, async/await, memória compartilhada e paralelismo; estudar mecanismos seguros sem prometer compatibilidade retroativa automática.
- Herança múltipla de classes, reflexão dinâmica abrangente, metaprogramação/macros complexas, verificação de efeitos/pureza avançada e recursos funcionais avançados não essenciais.
- Ecossistema amplo de bancos de dados, protocolos de rede, GUI, desenvolvimento de jogos, repositório de pacotes remoto e publicações automáticas. Etapa 09 planeja módulos e extensões locais para futuras entregas, sem aumentar as dependências obrigatórias do núcleo.
- ABI pública estável entre módulos binários compilados por versões diferentes; a primeira versão pode compilar módulos a partir de fonte. Estabilidade de ABI exigirá especificação e testes próprios.


---

## S02 — Léxico, sintaxe e layout

**Origem:** Tata_Etapa_02_Sintaxe_Gramatica_v0.2.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S02.1. Estilo e programa mínimo

A sintaxe de escrita usa português brasileiro, pontuação matemática convencional, blocos delimitados por indentação e expressões legíveis. Nenhuma forma inglesa é sinônimo de uma palavra-chave Tatá.

```text
# arquivo: ola.tata
mostrar("Olá, mundo!")
```

```text
# arquivo: apresentacao.tata
nome = ler("Qual é o seu nome? ")
mostrar("Olá, ", nome)
```

Não há função principal, classe, par de chaves ou ponto e vírgula obrigatórios. O driver escolherá a unidade de entrada e sintetizará seu ponto de entrada nativo conforme DEC-03. Os exemplos são exemplos de escrita, não resultados de execução.

**Convenções de estilo:** quatro espaços; nomes de variáveis e funções em letras minúsculas (por exemplo, `nome_completo`); tipos compostos com iniciais apropriadas (por exemplo, `Pessoa`); um comando simples por linha; espaços em torno de operadores binários; ausência de espaço entre o nome e os parênteses de chamada. Exceto onde indicado pela gramática, convenções de maiúsculas e nomes são recomendações de legibilidade, não mudanças na identidade dos identificadores.

### S02.2. Modelo do arquivo-fonte e Unicode

#### S02.2.1 Codificação e linhas

1. O arquivo-fonte de extensão canônica `.tata` é decodificado estritamente como UTF-8. Sequências inválidas e valores que não sejam escalares Unicode são erros.
2. Permitir um único BOM U+FEFF no início absoluto do arquivo; ele não participa dos tokens. U+FEFF bruto em qualquer outra posição é erro.
3. Aceitar LF e CRLF e convertê-los em LF para o reconhecimento de linhas; um CR isolado é erro. A análise preserva a correspondência com os offsets em bytes do original.
4. Fora de comentários e literais, somente U+0020 (espaço ASCII) é separador horizontal. Tabulação é proibida na indentação e no código; tabulação dentro de comentário é permitida. Dentro de texto/caractere, usar o escape de tabulação, nunca a tabulação bruta.
5. São proibidos em todo o fonte bruto: U+0000; caracteres com categoria geral Cc, exceto LF e TAB nas condições acima; U+2028/U+2029; os caracteres da propriedade Unicode Bidi_Control. U+FEFF só tem a exceção do BOM inicial. Controles necessários como dados podem ser escritos mediante escapes em literais.
6. Arquivos vazios ou contendo somente comentários/linhas brancas são sintaticamente aceitos. A última linha não precisa terminar em quebra de linha.

#### S02.2.2 Identificadores e palavras-chave

**Versão normativa das propriedades:** Unicode 16.0.0. Utilizar as tabelas versionadas UCD, XID_Start, XID_Continue, Default_Ignorable_Code_Point, Bidi_Control e normalização NFC (UAX #15/#31) fornecidas junto da implementação. Não depender da versão Unicode ou localidade configurada no Windows.

Definição do perfil Tatá, em operações sobre conjuntos de escalares:

```text
INICIO_ID = (XID_Start ∪ { "_" }) − Default_Ignorable_Code_Point
CONT_ID   = (XID_Continue ∪ { "_" }) − Default_Ignorable_Code_Point
CANDIDATO_ID = INICIO_ID CONT_ID*
IDENTIFICADOR = CANDIDATO_ID que satisfaz NFC(id) == id
                e não coincide com uma palavra reservada
```

As proibições globais de caracteres da seção 2.1 se aplicam também aos identificadores. Um identificador com composição diferente da NFC é **rejeitado**, não convertido silenciosamente; a mensagem indicará a grafia NFC disponível. A classificação de palavra reservada ocorre após essa verificação, usando a grafia inteira. Isso evita dividir `senãozinho` em duas palavras.

A identidade de nomes é por sequência exata de escalares, sensível a caixa e a acentos. Não há casefold, remoção de acentos, NFKC dos nomes ou aliases implícitos. `senão` é palavra-chave; `senao` é um identificador distinto, não uma palavra-chave. O contexto de um bloco é que torna `senao:` inválido como alternativa condicional. O compilador deve sugerir a grafia correta nos casos inequívocos, sem invalidar um uso legítimo do identificador. `Se` pode ser um nome, mas não inicia uma condição.

| Escrita | Resultado previsto |
|---|---|
| `preço`, `ação`, `pontuação` | Identificadores válidos em NFC |
| `_valor_2` | Identificador válido |
| `π` | Identificador permitido se satisfizer o perfil |
| `2valor` | Inválido: literal numérico sem separação ou nome começando por número |
| `função`, `senão`, `e` | Palavras reservadas; não podem ser identificadores |
| `funcao`, `senao`, `SENÃO` | Nomes distintos, não sinônimos das palavras reservadas |
| `senãozinho` | Identificador único |
| `😊` | Não é identificador; permitido em texto/caractere conforme as regras |
| letra + marca de combinação que admite composição NFC | Se a sequência não estiver em NFC, rejeitar com sugestão correspondente |
| nome com ZWJ, controle bidi ou outro ignorável excluído | Rejeitar |

O compilador deve alertar, sem alterar a identidade dos nomes, quando nomes distintos visíveis no mesmo escopo, ou um nome e uma palavra reservada, tenham o mesmo esqueleto de confundibilidade visual definido pelo UTS #39 da versão 16.0.0. O escopo de resolução e a política operacional de diagnósticos serão fechados na Etapa 05. A regra não transforma Unicode visualmente semelhante em equivalência lexical. Os testes integrais de Unicode e de confundibilidade continuam pendentes.

**Textos não são normalizados pelo compilador.** NFC obrigatório para nomes não altera conteúdos literais, comentários, arquivos lidos ou dados de entrada. Assim, a escolha de grafia de um texto é preservada, após interpretação dos escapes.

#### S02.2.3 Posições para diagnósticos

Todo token deve manter o intervalo original em bytes UTF-8 (início inclusivo, fim exclusivo). Para apresentação ao autor, usar linha física e coluna em escalares Unicode, começando em 1; o BOM inicial não conta na coluna, CRLF é uma quebra física. A representação visual de colunas para editor/LSP será adaptada pela integração da Etapa 09. Nunca perder a localização original ao normalizar terminadores ou inserir tokens artificiais.

### S02.3. Comentários, linhas lógicas e blocos

#### S02.3.1 Comentários e delimitadores

- `#` inicia comentário até o final da linha física, exceto dentro de texto/caractere. Comentários não têm efeito semântico; comentário de linha também pode seguir uma instrução.
- Não há comentário de bloco na gramática inicial. Não usar `//` nem `/* ... */`.
- Não há ponto e vírgula, nem duas instruções simples na mesma linha lógica.
- Quebras físicas dentro de delimitadores balanceados `()`, `[]` ou `{}` não encerram a instrução nem mudam a indentação estrutural. Não há continuação por barra invertida; usar delimitadores.
- Chaves são delimitadores de literal de mapa, não marcadores de bloco.
- Delimitadores abertos/fechados devem corresponder; não podem atravessar o fim do arquivo sem fechamento. Comentários e literais não alteram a pilha de delimitadores.

```text
# Comentário de linha
mostrar(
    "Uma mensagem",
    "Outra mensagem", # vírgula final permitida neste contexto
)
```

#### S02.3.2 Regra formal de layout

O analisador léxico produz tokens especiais NOVA_LINHA, INDENTA, DESINDENTA e FIM. Inicialmente a pilha de indentação é [0], a pilha de delimitadores é vazia e nenhuma linha lógica foi iniciada.

Para cada linha física, fora de delimitadores abertos:

1. Ignorar linhas constituídas somente por espaços ou espaços seguidos de comentário. Elas não emitem NOVA_LINHA, INDENTA ou DESINDENTA. A primeira linha que contém código deve iniciar na coluna 1 (recuo 0).
2. Contar espaços no início, até o primeiro caractere significativo. Não expandir TAB.
3. Se o recuo for igual ao topo, não emitir token de layout. Se for maior, deve superar exatamente em quatro espaços; empilhar e emitir INDENTA. Se for menor, ele deve corresponder a um nível existente; desempilhar até esse nível e emitir um DESINDENTA por nível encerrado.
4. Processar os tokens e atualizar a pilha de delimitadores. Quando a última quebra da linha lógica ocorrer fora de todos os delimitadores, emitir NOVA_LINHA após os tokens do comando. Se algum delimitador estiver aberto, seguir para a próxima linha física sem novo controle de recuo.
5. No fim do arquivo, rejeitar delimitador/literal não fechado; caso a última linha lógica válida não tenha terminador físico, sintetizar NOVA_LINHA. Emitir DESINDENTA para todos os níveis restantes, então exatamente um FIM.

O lexer verifica a regularidade do recuo; o parser exige que os aumentos ocorram apenas onde uma produção requer INDENTA. Assim, um aumento de quatro espaços após uma instrução comum não se torna um bloco válido. Um cabeçalho com dois-pontos exige NOVA_LINHA, INDENTA, pelo menos uma instrução ou membro aceito, e DESINDENTA. Para um bloco intencionalmente vazio, escrever `passar`. Não aceitar bloco preenchido apenas por comentário e não aceitar bloco na mesma linha do cabeçalho.

```text
se verdadeiro:
    mostrar("Dentro")
    se falso:
        passar
senão:
    mostrar("Alternativa")

mostrar("Fora")
```

O primeiro trecho começa com `se`, `verdadeiro`, `:`, NOVA_LINHA, INDENTA, IDENTIFICADOR, `(`, TEXTO_LITERAL, `)`, NOVA_LINHA. O lexer não inventa palavras de encerramento. O parser associa `senão` ao bloco do `se` no mesmo nível, respeitando os DESINDENTA.

### S02.4. Vocabulário reservado (consolidado)

47 palavras-chave ativas, exatas em caixa/acentuação, sem futuras reservas no léxico:

`abstrata`, `ancestral`, `até`, `ausente`, `capturar`, `caso`, `classe`, `como`, `constante`, `construtor`, `continuar`, `detalhar`, `e`, `em`, `enquanto`, `escolher`, `este`, `estática`, `falso`, `finalmente`, `função`, `herda`, `implementa`, `importar`, `interface`, `lançar`, `módulo`, `não`, `ou`, `padrão`, `para`, `parar`, `passar`, `privado`, `protegido`, `público`, `registro`, `repetir`, `retornar`, `se`, `senão`, `sobrescrever`, `tentar`, `variável`, `verdadeiro`, `vezes`, `virtual`.

36 predefinidos globais protegidos, não palavras-chave:

`aproximar`, `booleano`, `caractere`, `decimal`, `decimal32`, `decimal64`, `dicionário`, `escrever`, `falha`, `inteiro`, `inteiro16`, `inteiro32`, `inteiro64`, `inteiro8`, `intervalo`, `ler`, `ler_opcional`, `lista`, `mostrar`, `natural`, `natural16`, `natural32`, `natural64`, `natural8`, `obter_valor`, `opcional`, `presente`, `tamanho`, `tamanho_bytes`, `tem_valor`, `tentar_converter`, `texto`, `truncar`, `tupla`, `valor_ou`, `vazio`.

Nomes de membros qualificados e segmentos de módulo seguem C02. Nomes ingleses não recebem significado de palavra-chave por tradução.

### S02.5. Léxico dos literais

#### S02.5.1 Números

Sinais são operadores separados, exceto o sinal opcional dentro de um expoente. O ponto ASCII é separador decimal; a vírgula separa argumentos, elementos ou rótulos. Não há separador de milhar por localidade; sublinhados podem agrupar dígitos.

Definição léxica EBNF/esquema parametrizado:

```text
D2       = "0" | "1"
D8       = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7"
D10      = D8 | "8" | "9"
D16      = D10 | "a" | "b" | "c" | "d" | "e" | "f"
               | "A" | "B" | "C" | "D" | "E" | "F"
DIGITOS(D) = D { D | "_" D }
EXPOENTE = ("e" | "E") ["+" | "-"] DIGITOS(D10)
INTEIRO_LITERAL = "0b" DIGITOS(D2) | "0o" DIGITOS(D8)
                 | "0x" DIGITOS(D16) | DIGITOS(D10)
DECIMAL_LITERAL = DIGITOS(D10) "." DIGITOS(D10) [EXPOENTE]
                  | DIGITOS(D10) EXPOENTE
```

Regras complementares necessárias para reconhecimento determinístico:

- Um prefixo de base reconhecido (`0b`, `0o` ou `0x`, obrigatoriamente minúsculo) inicia o literal dessa base; não retornar a inteiro decimal se seus dígitos forem inválidos ou ausentes. `0b102`, `0x` e `0x_FF` são erros. `012` é decimal, não octal.
- No caminho decimal, o ponto passa a integrar um literal somente se for imediatamente seguido de dígito ASCII; caso contrário é um token de acesso a membro. Havendo expoente adjacente `e`/`E`, exigir seus dígitos. `1.e3` não é uma notação decimal (pode ser analisado como acesso a membro e será sujeito à semântica).
- Não dividir um literal malformado em um número válido e nome/dígitos adjacentes. A continuação imediata por XID_Continue, sublinhado ou dígito que não faça parte do literal exige erro. Ex.: `1__000`, `123kg`, `2e+`.
- Letras de identificador e dígitos Unicode fora de ASCII não integram os tokens de números; valores e limites são verificados na Etapa 03. Não há sufixos de tipo nesta revisão.
- O lexer não escolhe largura, precisão, representação inteira ou de ponto flutuante; produz categoria léxica e descrição exata do literal. A Etapa 03 definirá o modelo numérico, sua inferência e conversões.

| Aceitos lexicalmente | Escritas inválidas como números |
|---|---|
| `0`, `012`, `42`, `1_000_000` | `1__000`, `1_`, `123kg` |
| `0b1010`, `0o17`, `0xFF` | `0b102`, `0x`, `0XFF` |
| `3.14`, `0.5`, `1.2e-3`, `2E+2` | `.5`, `1.`, `2e+`, `1,5` (não é literal decimal) |

Ex.: `mostrar(1, 5)` são dois argumentos, não o número um vírgula cinco. Para um decimal, escrever `mostrar(1.5)`.

#### S02.5.2 Texto, caractere e escapes

- **TEXTO_LITERAL:** aspas duplas, zero ou mais escalares/escapes, aspas duplas de fechamento na mesma linha física.
- **CARACTERE_LITERAL:** aspas simples; depois de decodificar escapes, deve existir exatamente um valor escalar Unicode. Um grafema com vários escalares não é um caractere singular desta forma. A Etapa 03 definirá sua representação de tipo.
- Os tokens de literal não emitem delimitadores nem comentários internos. Proibir quebra física, tabulação bruta, controles crus proibidos e a aspa delimitadora não escapada dentro do literal. Não há aspas triplas, literais multilinha brutos ou concatenação de literais adjacentes nesta versão da gramática.
- Uma barra invertida introduz obrigatoriamente escape da tabela abaixo. Um escape Unicode exige de 1 a 6 dígitos hexadecimais entre chaves, representando valor entre U+0000 e U+10FFFF, excluindo U+D800–U+DFFF.

| Escape | Valor decodificado |
|---|---|
| `\\` | Barra invertida |
| `\"` | Aspa dupla |
| `\'` | Aspa simples |
| `\n` | Nova linha LF |
| `\r` | Retorno CR |
| `\t` | Tabulação |
| `\0` | Escalar U+0000 |
| `\u{1F600}` | Escalar Unicode (exemplo: 😀) |

Formalmente, TEXTO_LITERAL contém zero ou mais itens (ESCALAR_PERMITIDO_DUPLO ou ESCAPE), entre aspas duplas; CARACTERE_LITERAL contém exatamente um item (ESCALAR_PERMITIDO_SIMPLES ou ESCAPE), entre aspas simples. ESCALAR_PERMITIDO exclui a própria aspa, barra invertida, quebra física e controles proibidos acima. ESCAPE sintaticamente é barra invertida seguida de um dos sinais da tabela ou de `u{` + 1 a 6 D16 + `}`; checar validade escalar antes de aceitar. Um único escape produz exatamente um escalar. Texto e caractere mantêm os valores decodificados sem normalização.

```text
mensagem = "Olá, Tatá!"
letra = 'ç'
emoji = '\u{1F600}'
mostrar("Linha 1\nLinha 2")
mostrar("# é apenas texto")
```

Não aceitar escape desconhecido como `\q`, substituto UTF-16 isolado como `\u{D800}`, texto sem fechamento ou `'ab'` como caractere.

#### S02.5.3 Outros literais e compostos

As palavras `verdadeiro`, `falso` e `ausente` são literais reservados. `ausente` reserva a representação sintática do valor ausente, não um ponteiro nulo inseguro. A tipagem será estabelecida na Etapa 03.

| Forma | Leitura sintática |
|---|---|
| `[1, 2, 3]` e `[]` | Lista, inclusive vazia |
| `{"nome": "Ana", "idade": 20}` e `{}` | Mapa de pares chave:valor, inclusive vazio |
| `(1, "Ana")` | Tupla de dois elementos |
| `(1,)` | Tupla de um elemento |
| `(1)` | Expressão agrupada, não tupla |
| `()` | Não é um literal; permitido apenas como lista vazia de argumentos/parâmetros |

Permitir vírgula final em listas delimitadas de elementos, argumentos, parâmetros, parâmetros genéricos e opções de detalhamento. Não permitir vírgula final em rótulos de caso ou listas de bases/interfaces não delimitadas. Não há inferência definida ainda do tipo de uma coleção vazia ou dos tipos comuns entre elementos; a análise sintática apenas reconhece sua forma.

### S02.6. Operadores e precedência

Operadores e símbolos são reconhecidos preferindo o terminal suportado mais longo. Priorizar a identificação de sequências deliberadamente não suportadas `++`, `--`, `&&`, `||`, `//`, `/*`, `*/`, `:=`, `<>`, `=>`, `===` e `!==` (erro lexical), evitando reinterpretá-las como operações diferentes. `!=` é suportado; `!` sozinho é inválido. `1 - -2` é sintaxe permitida, mas `1--2` é erro. Outros símbolos não definidos, como `;`, `?`, `@`, não são tokens válidos.

| Prioridade (13 = maior) | Grupo | Escrita | Associação |
|---:|---|---|---|
| 13 | Pós-fixos | membro `.`, índice `[]`, chamada `()`, chamada genérica `::[T]()` | da esquerda para a direita |
| 12 | Potência | `**` | à direita |
| 11 | Prefixos numéricos e inversão de bits | `+`, `-`, `~` | prefixos aninhados à direita |
| 10 | Multiplicativos | `*`, `/`, `%` | à esquerda |
| 9 | Aditivos | `+`, `-` | à esquerda |
| 8 | Deslocamentos | `<<`, `>>` | à esquerda |
| 7 | E de bits | `&` | à esquerda |
| 6 | OU exclusivo de bits | `^` | à esquerda |
| 5 | OU de bits | `\|` | à esquerda |
| 4 | Comparação | `==`, `!=`, `<`, `<=`, `>`, `>=` | sem encadeamento |
| 3 | Negação lógica | `não` | prefixo |
| 2 | Conjunção lógica | `e` | à esquerda |
| 1 | Disjunção lógica | `ou` | à esquerda |
| — | Atribuições | `=`, `+=`, `-=`, `*=`, `/=`, `%=`, `**=`, `&=`, `\|=`, `^=`, `<<=`, `>>=` | somente instruções, não expressões |

Parênteses agrupam expressões e podem mudar o agrupamento. A gramática da potência permite prefixo no expoente (por exemplo, `2 ** -3`); à esquerda, a potência tem precedência sobre o sinal. A escolha matemática de resultados, divisão, estouro, precisão, combinação de tipos e ordem de avaliação/curto-circuito dependerá das Etapas 03–04. Esta tabela define agrupamento sintático, não avaliação em tempo de execução.

```text
1 + 2 * 3         # Agrupa: 1 + (2 * 3)
2 ** 3 ** 2       # Agrupa: 2 ** (3 ** 2)
-2 ** 2           # Agrupa: -(2 ** 2)
não a == b        # Agrupa: não (a == b)
a ou b e c        # Agrupa: a ou (b e c)
```

Comparações múltiplas são escritas explicitamente: `1 < x e x < 5`, não `1 < x < 5`. `=` não retorna valor e não pode ocorrer como expressão dentro de condição/argumento. `==` compara. Usar `contador += 1`, e não incremento/decremento de C. Operadores de bits são símbolos diferentes dos operadores lógicos; `^` não significa potência.

**Pontuação:** `(`, `)`, `[`, `]`, `{`, `}`, `:`, `,`, `.`, `->` e `::`. `->` antecede tipo de retorno; `::` é prefixo de argumentos explícitos de tipo em chamadas, não operador de escopo de módulos. Módulos e membros usam ponto.

### S02.7. Instruções, declarações e estruturas

#### S02.7.1 Declaração compacta e explícita

```text
nome = "Ana"                  # forma usual, com inferência
idade: inteiro = 21           # declaração tipificada
variável tentativas = 3        # criação explícita com inferência
variável pontos: inteiro = 0  # criação explícita tipificada
constante máximo = 10
```

Toda declaração local contém inicializador. A instrução `nome = expressão` é analisada sintaticamente como atribuição de nome; semanticamente, o uso usual cria um nome local inicializado quando não existe um vínculo visível, ou atualiza um vínculo mutável existente com tipo compatível. Não permitir que esse segundo uso altere silenciosamente o tipo. Escopo e regras de visibilidade serão fechados nas Etapas 03 e 05. A forma explícita `variável` ou `nome: tipo = expressão` expressa intenção de declaração no escopo atual; não é uma forma de mudar o tipo de um nome já declarado no mesmo escopo. Sombreamento intencional exigirá regras explícitas, não será obtido por mero erro de grafia.

Formas tipificadas e inferidas de uma única declaração são alternativas, não duas declarações do mesmo nome a serem escritas em sequência.

O parser reconhece o possível alvo de uma atribuição com as seguintes condições adicionais obrigatórias, após a produção `instrucao_posfixa`:

1. Havendo operador de atribuição, o pós-fixo à esquerda deve ser um IDENTIFICADOR sozinho ou terminar em acesso a membro ou índice. Exemplos: `x = 2`, `este.nome = nome`, `itens[0] += 1`.
2. Um literal, `este`/ `ancestral` sem membro, uma expressão agrupada sozinha ou uma chamada como sufixo final não são alvos. `1 = 2`, `(x) = 2`, `f() = 2` são erros de sintaxe contextual.
3. Sem operador de atribuição, uma instrução pós-fixa deve terminar em chamada normal ou genérica. Expressão isolada sem chamada final não é instrução; `x` e `2 + 2` são rejeitados. Use `mostrar(...)` quando desejar exibir um valor.
4. Atribuir a membro/índice não introduz novo vínculo local. Operadores compostos exigem alvo existente. Mutabilidade, valor inicializado, possibilidade real de usar o alvo e chamadas válidas são análise semântica futura; a forma sintática aceita não garante segurança.
5. Não usar atribuições encadeadas (`a = b = c`), desestruturação ou múltiplos alvos nesta gramática inicial.

A escolha sintática de `nome: tipo = ...` e de instrução pós-fixa é inequívoca: depois do nome, dois-pontos isolados introduzem declaração tipificada; `::` é um token diferente. O lexer nunca confunde as duas formas.

#### S02.7.2 Controle de fluxo — formas sintáticas

```text
nota = 8

se nota >= 7:
    mostrar("Aprovado")
senão se nota >= 5:
    mostrar("Recuperação")
senão:
    mostrar("Reprovado")
```

```text
contador = 1

enquanto contador <= 10:
    mostrar(contador)
    contador += 1

para nome em ["Ana", "João"]:
    mostrar(nome)

repetir 5 vezes:
    mostrar("Tatá")

resposta = ""
repetir:
    resposta = ler("Continuar? ")
até resposta == "não"
```

```text
opção = 2
escolher opção:
    caso 1, 2:
        mostrar("Primeira opção")
    caso 3:
        passar
    padrão:
        mostrar("Outra opção")
```

- `senão se` são duas palavras-chave. `senão` isolado é uma única opção final do encadeamento; a indentação define a associação.
- `repetir expressão vezes:` e `repetir: ... até expressão` são duas formas com cabeçalhos diferentes. Na segunda, `até` fica alinhado ao `repetir` e encerra com NOVA_LINHA, sem dois-pontos.
- `escolher` exige ao menos um `caso`, com `padrão` opcional, único e final. O corpo contém ramos, não comandos soltos. Um caso pode enumerar vários rótulos separados por vírgula. Não há sintaxe de casamento de padrões avançados nesta versão.
- `parar`, `continuar` e `passar` são instruções sem operandos; `passar` expressa um bloco sem ação. `retornar` aceita expressão opcional. O parser não confunde contexto de laço/função com léxico. Rejeitar `parar`, `continuar` ou `retornar` fora dos contextos semanticamente permitidos é tarefa das etapas de fluxo, funções e segurança; a aceitação sintática de um comando isolado não autoriza seu uso em qualquer contexto.

Tipos de condições, avaliação de limites, intervalos/coleções, quantidade negativa de repetições, seleção de ramos, saídas e erros serão especificados na Etapa 04, não nesta.

#### S02.7.3 Arquivo de entrada e módulo importado

Cabeçalho opcional `módulo caminho`; em seguida, zero ou mais importações `importar caminho [como alias]`. Caminhos têm segmentos IDENTIFICADOR separados por ponto. Importações devem anteceder as declarações e instruções. Não há importação implícita por rede, nome de pacote dinâmico ou importação por curinga na base sintática.

```text
# módulo biblioteca
módulo utilidades
público constante versão = "1.0"

público função dobro(valor: inteiro) -> inteiro:
    retornar valor * 2
```

```text
# arquivo de entrada
importar utilidades como util

mostrar(util.dobro(7))
```

O driver seleciona um único símbolo inicial: `arquivo_entrada`, que admite declarações e instruções de topo, ou `arquivo_modulo`, que admite somente declarações de topo. Um módulo importado não executa instruções de topo. Constantes de módulo que sejam declaradas na gramática não devem causar efeitos de execução por importação: avaliação constante, resolução de arquivos e inicialização segura ficam para Etapas 03 e 05. Não permitir funções/classes locais aninhadas no recorte inicial, para não presumir closures e seus contratos de propriedade.

### S02.8. Formas de extensão já previstas na gramática

As produções desta seção são **contratos sintáticos de referência** das futuras etapas. Não antecipam suas regras de tipos, despachos, tempos de vida, resolução ou otimização.

#### S02.8.1 Funções e genéricos

```text
função somar(a: inteiro, b: inteiro) -> inteiro:
    retornar a + b

função saudar(nome: texto):
    mostrar("Olá, ", nome)

função identidade[T](valor: T) -> T:
    retornar valor

resultado = somar(10, 20)
exemplo = identidade::[inteiro](42)
```

- Parâmetros de funções nomeadas exigem anotação de tipo. Tipo de retorno é sintaticamente opcional, e regras de sua inferência ou ausência de retorno ficam para a Etapa 05.
- Declaração de parâmetro genérico usa `[T]`; um limite candidato pode ser escrito `[T: Interface]`. Tipo parametrizado usa `lista[inteiro]`, inclusive composição aninhada, como `lista[lista[inteiro]]`. Nomes qualificados de tipo utilizam ponto antes da lista de argumentos.
- Chamadas comuns podem inferir os argumentos genéricos quando possível. Quando explícitos, `identidade::[inteiro](42)` distingue tipo genérico de `itens[0]` (indexação). A sintaxe `f::[T]` sem parênteses de chamada não existe nesta revisão. Não usar `<T>` para genéricos, para não disputar tokens de comparação.
- Argumentos posicionais e listas vazias de parâmetros/chamadas são suportados sintaticamente; argumentos nomeados, parâmetros padrão, variádicos e funções locais não foram incluídos no recorte inicial. Sobrecarga, seleção e restrições de tipos serão detalhadas na Etapa 05.

#### S02.8.2 Classes, interfaces e registros

```text
interface Apresentável:
    função apresentar()

classe Pessoa implementa Apresentável:
    privado nome: texto

    público construtor(nome: texto):
        este.nome = nome

    público função apresentar():
        mostrar("Meu nome é ", este.nome)

pessoa = Pessoa("Ana")
pessoa.apresentar()
```

```text
abstrata classe Forma:
    público abstrata função área() -> decimal

classe Quadrado herda Forma:
    privado lado: decimal

    construtor(lado: decimal):
        este.lado = lado

    público sobrescrever função área() -> decimal:
        retornar este.lado * este.lado
```

```text
registro Ponto:
    x: decimal
    y: decimal
```

- Cabeçalho de classe admite, nessa ordem, `abstrata` opcional, `classe`, nome e parâmetros genéricos opcionais, `herda` com no máximo uma classe base, `implementa` com uma ou mais interfaces. Interface admite `herda` com lista de interfaces. Registro é forma sintática de dados compostos, a detalhar na Etapa 03.
- Corpo de classe admite campos tipados (com inicializador opcional), campos constantes tipados com inicializador, construtor e métodos. Campo sem inicializador é uma declaração de membro, não autorização para leitura não inicializada. Construção e segurança serão verificadas nas Etapas 06 e 08. `este` e `ancestral` são expressões reservadas cuja validade contextual será definida na Etapa 06.
- `público`, `privado`, `protegido` são posições de visibilidade de membros; no topo somente `público` ou `privado`. Cada método tem no máximo um modificador de categoria sintático: `virtual`, `sobrescrever`, `abstrata` ou `estática`. Assinatura abstrata não tem corpo nem dois-pontos; método comum tem bloco. A regra final de visibilidade, despacho, abstração, override, inicialização, identidade e representação é da Etapa 06.
- Corpo de interface contém assinaturas sem bloco (ou `passar`); registro contém campos tipados (ou `passar`); classes/interfaces/registros não executam comandos de console soltos no corpo. Classe não é obrigatória para declarar função ou iniciar aplicativo.

#### S02.8.3 Casca de `detalhar`

```text
detalhar(memória.armazenamento = pilha, otimização = "velocidade"):
    x = 3
    mostrar(x)
```

A forma de superfície é `detalhar(chave = expressão, ...):` com pelo menos uma opção e um bloco ordinário. Chaves são identificadores ou caminhos pontuados, e a gramática delimita expressões por vírgulas. As chaves e os valores acima são ilustrativos da superfície; o catálogo final consta em S07 e C09, ainda não implementado. Esta forma permite blocos de instruções aninhados; em v0.2.0 não envolve declarações estruturais de topo de um módulo importado. A Etapa 07 decidirá categorias, constantes de política, escopo/precedência, conflitos e eventuais extensões de declaração de forma versionada.

Uma expressão aceita na posição de opção não autoriza avaliação dinâmica da política, alocação arbitrária ou segurança reduzida. O analisador semântico deve rejeitar políticas desconhecidas/incompatíveis conforme DEC-09. O bloco do código usa as mesmas produções e a mesma Tatá IR do modo simples, não um segundo dialeto.

### S02.9. Diagnósticos e critérios de boa formação

#### S02.9.1 Registro inicial de mensagens propostas

Os códigos abaixo são propostas estáveis desta especificação; o verificador da seção 10 não é a implementação desses diagnósticos. Manter posições originais, motivo e sugestões educativas, em conformidade com REQ-14.

| Código proposto | Condição | Sugestão |
|---|---|---|
| TATA-E0201 | UTF-8/BOM/terminador inválido | Salve como UTF-8; use LF/CRLF e BOM apenas no início. |
| TATA-E0202 | Caractere de controle/invisível proibido | Remova-o ou escreva escape se ele for dado de um literal. |
| TATA-E0203 | Identificador não NFC | Mostrar a forma composta correspondente; não substituir sem indicação. |
| TATA-E0204 | Tabulação no código | Configure o editor para inserir espaços. |
| TATA-E0205 | Recuo inicial, salto ou desindentação inválidos | Use quatro espaços por nível e retorne a nível aberto. |
| TATA-E0206 | Delimitador incompatível/ausente | Indicar onde o delimitador abriu e o fechamento esperado. |
| TATA-E0207 | Literal numérico ou separador inválido | Corrigir dígitos, base, separador ou expoente. |
| TATA-E0208 | Texto/caractere/escape inválido | Indicar delimitador, escape ou quantidade de escalares. |
| TATA-E0209 | Operador/símbolo não suportado | Ex.: trocar `&&` por `e`, ou `++` por `+= 1` quando apropriado. |
| TATA-E0210 | Cabeçalho ou bloco inválido | Indicar `:`, quebra, recuo ou `passar` que falta. |
| TATA-E0211 | Alternativa/reservada escrita incorretamente no contexto | Ex.: sugerir `senão` em alternativa de um se. |
| TATA-E0212 | Alvo ou instrução pós-fixa inválida | Usar nome/membro/índice adequado ou chamada de função. |
| TATA-E0213 | Atribuição em expressão ou comparação encadeada | Usar `==` se era comparação; separar comparações por `e`. |
| TATA-E0214 | Declaração/estrutura inválida nesse tipo de arquivo | Mover importação para o prefixo ou instrução para entrada/função. |
| TATA-E0215 | Histórico (não emitível na edição 1.0): palavra reservada de extensão então sem produção | Explicar que a sintaxe será especificada em etapa posterior. |

Exemplo conceitual de diagnóstico (o compilador ainda não existe):

```text
erro [TATA-E0205]: indentação inválida
  arquivo: exemplo.tata, linha 2, coluna 1
  motivo: o nível aumentou em dois espaços; um bloco novo exige quatro
  sugestão: ajuste o recuo para quatro espaços
```

O código real de erro deve corresponder ao motivo detectado; para tabulação no código, usar TATA-E0204. Os testes de diagnóstico e recuperação do parser serão feitos quando o frontend for implementado, e a Etapa 10 consolidará a matriz de conformidade.

#### S02.9.2 Extensibilidade sem romper a arquitetura

Para considerar um arquivo bem formado na Etapa 02, aplicar nesta ordem o léxico, escolha do símbolo inicial, gramática do Apêndice A e condições estruturais da seção 7.1. Para considerar um programa Tatá **válido**, ainda será necessário aplicar resolução, tipos, contexto, políticas e segurança das etapas posteriores.

Novas formas sintáticas deverão registrar nova versão, decisão afetada, motivo e casos de aceitação/rejeição. Não redefinir uma palavra prévia ou alterar a precedência silenciosamente. A gramática da versão estável só será congelada após a revisão da Etapa 10, conservando decisões aprovadas e mudanças justificadas.


---

## S03 — Tipagem, valores e operações

**Origem:** Tata_Etapa_03_Variaveis_Tipos_v0.3.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S03.1. Sistema de tipos e identidade

- Tipagem estática forte com inferência local: cada vínculo possui tipo concreto fixado na declaração, mesmo se o autor não o escreve. Atribuições posteriores devem satisfazer esse tipo.
- Não existe tipo dinâmico universal, conversão implícita arbitrária ou ausência de valor dentro de um tipo comum.
- Tipos simples têm nomes portugueses; os aliases `inteiro`, `natural` e `decimal` são sinônimos de tipos concretos e não tipos distintos.
- Tipos parametrizados têm identidade pelo construtor e seus argumentos canônicos, na ordem. São invariantes: `lista[inteiro8]` e `lista[inteiro16]` são tipos diferentes.
- Registros, classes e interfaces têm identidade nominal por declaração resolvida e pelos argumentos de tipo, quando genéricos. Dois registros com campos iguais não são automaticamente o mesmo tipo. Resolução de módulos/genéricos na Etapa 05; relações de classes/interfaces na Etapa 06.
- Código seguro não pode acessar valor não inicializado, ponteiro cru de usuário, reinterpretar bytes livremente como outro tipo ou liberar memória arbitrariamente (DEC-08). O mecanismo concreto de propriedade e tempo de vida será fechado na Etapa 08.

~~~text
nome = "Ronalde"             # texto
idade = 21                   # inteiro32
altura = 1.75                # decimal64
ativo = verdadeiro           # booleano
letra = 'A'                  # caractere
~~~

Todos os exemplos são escritos na sintaxe da Tatá; ainda não foram compilados pela Tatá.

### S03.2. Catálogo dos tipos fundamentais

#### S03.2.1 Escalares de largura fixa

Tamanhos canônicos de armazenamento e alinhamentos do perfil Windows x64, em bytes. Otimizações podem eliminar armazenamentos ou escolher representações internas equivalentes sem mudar o tipo observável.

| Tipo concreto | Bytes | Alinhamento | Domínio |
|---|---:|---:|---|
| inteiro8 | 1 | 1 | -128 a 127 |
| inteiro16 | 2 | 2 | -32.768 a 32.767 |
| inteiro32 | 4 | 4 | -2.147.483.648 a 2.147.483.647 |
| inteiro64 | 8 | 8 | -9.223.372.036.854.775.808 a 9.223.372.036.854.775.807 |
| natural8 | 1 | 1 | 0 a 255 |
| natural16 | 2 | 2 | 0 a 65.535 |
| natural32 | 4 | 4 | 0 a 4.294.967.295 |
| natural64 | 8 | 8 | 0 a 18.446.744.073.709.551.615 |
| decimal32 | 4 | 4 | Valores finitos no formato IEEE 754 binary32 |
| decimal64 | 8 | 8 | Valores finitos no formato IEEE 754 binary64 |
| booleano | 1 | 1 | falso ou verdadeiro |
| caractere | 4 | 4 | Escalar Unicode válido de U+0000 a U+10FFFF, excluindo U+D800–U+DFFF |

**Aliases canônicos:** `inteiro = inteiro32`, `natural = natural32`, `decimal = decimal64`. Inteiros de 32 bits favorecem vetores compactos; a opção de 64 bits cobre valores maiores. Decimal64 privilegia precisão usual e operações nativas. Não há inteiro de precisão arbitrária em tempo de execução na 1.0; obter o valor matemático exato de um literal no compilador não cria um tipo ilimitado de runtime.

**Inteiros:** armazenamento em largura fixa, complemento de dois nos tipos assinados. Para largura W, a faixa assinada é [-2^(W-1), 2^(W-1)-1]; a faixa natural é [0, 2^W-1]. Operações matemáticas fora da faixa não dão volta modular nem saturam silenciosamente.

**Booleano:** falso e verdadeiro são distintos de inteiros. Na forma materializada, 0 representa falso e 1 verdadeiro; outros valores crus são inválidos. IR pode usar representação equivalente. Não há coerção numérica, de texto, comprimento ou presença opcional para booleano. Condições exigirão booleano na Etapa 04.

**Caractere:** um valor escalar Unicode, não byte UTF-8, unidade UTF-16 ou grafema visual. Um emoji pode ser um escalar; sequências de emoji ou letras decompostas podem ter vários. U+0000 é dado válido quando escrito mediante escape. A representação canônica usa código escalar de 32 bits e deve impedir construção de valor inválido.

#### S03.2.2 Decimais em ponto flutuante binário

O nome `decimal` descreve números fracionários, **não uma representação decimal exata de base 10**.

| Formato | Precisão de significando | Menor subnormal positivo | Maior finito positivo aproximado |
|---|---:|---|---|
| decimal32 (binary32) | 24 bits | 2^-149 | 3,402823466 × 10^38 |
| decimal64 (binary64) | 53 bits | 2^-1074 | 1,7976931348623157 × 10^308 |

Adotar arredondamento para o mais próximo, empate para significando par (round-to-nearest, ties-to-even; RNE). Preservar subnormais; não descartar silenciosamente para zero. Zero pode ter sinal positivo ou negativo, com igualdade numérica entre ambos. Negação e multiplicação/divisão conservam as regras de sinal; soma de dois zeros de mesmo sinal o conserva, cancelamento exato de sinais opostos resulta em +0.

Somente valores **finitos** são decimais válidos. NaN e infinitos não são valores da linguagem. Resultado arredondado para infinito é falha de faixa; divisão por qualquer zero, inclusive -0.0, é falha. Resultados muito pequenos podem arredondar para subnormal ou zero com sinal. Isso é aproximação especificada, não volta modular. Não reassociar operações, usar precisão de intermediário diferente ou fundir operações quando isso altera os valores ou falhas. Operações especiais podem ser acrescentadas pela biblioteca com contrato explícito.

`0.1` costuma não ser exatamente representável em binário. Não prometer exatidão de base dez; cálculo que a exige pode usar inteiros escalados (por exemplo, centavos) ou futuro módulo decimal exato, não dependência da versão inicial.

#### S03.2.3 Texto e ausência de resultado

**texto:** sequência imutável de escalares em UTF-8 válido, preservada após decodificar escapes. Conteúdo pode conter U+0000 e sequências compostas/decompostas. NFC da Etapa 02 se refere a identificadores, não a dados. Não tratar zero como terminador textual. Tamanho útil varia com a quantidade de bytes UTF-8; cabeçalho, handle, capacidade, compartilhamento e alocação estão pendentes da Etapa 08.

**vazio:** ausência de resultado utilizável de uma chamada, não um valor armazenável nem `ausente`. Pode ser tipo de retorno (`-> vazio`; Etapa 05). Não pode ser variável, parâmetro de valor, campo, elemento de coleção, payload de opcional ou operando. Chamada sem resultado pode ser instrução. A gramática não possui literal `()`.

### S03.3. Variáveis, mutabilidade e constantes

#### S03.3.1 Vínculos locais

~~~text
nomes = ["Ana", "Bia"]                # introdução se ainda não existe vínculo visível
idade: inteiro8 = 21                  # declaração tipificada
variável tentativas = 3               # declaração intencional inferida
variável pontos: inteiro16 = 0
~~~

Para `x = expressão`, consultar o ambiente de nomes visíveis. Se x é vínculo mutável, atualizar com tipo compatível; se x é constante, rejeitar. Se x não tem vínculo visível, inferir tipo concreto e declarar x inicializado. Verificar o inicializador no ambiente anterior à introdução do vínculo; não ler x não inicializado no próprio inicializador. Nomes protegidos do ambiente predefinido seguem DEC-29.

As formas `variável x = ...`, `variável x: T = ...` e `x: T = ...` expressam declaração no escopo atual. Declarar duas vezes o mesmo nome no mesmo escopo é erro; sombreamento deliberado em outro escopo depende da política explícita a formalizar na Etapa 05. Não usar declaração para mudar tipo de um vínculo existente.

Não existem locais sem inicializador, zero/ausência padrão arbitrários ou memória disponível como valor antes de inicialização. Escopos exatos de laços, ramos, módulos, parâmetros e durações ficam nas Etapas 04–05. Diagnosticar grafias próximas quando provável erro de nome, sem alterar código silenciosamente.

Atribuição a membro/índice não introduz vínculo local, exige lugar permitido e valor/vínculo mutável. Operador composto exige alvo existente, usa tipo do operador e converte implicitamente o resultado ao tipo fixo do alvo. Não estreitar sem autorização. O lugar de armazenamento deve ser avaliado uma única vez; se o cálculo ou sua verificação falhar, não efetivar a atualização pretendida. Ordem geral de avaliação e efeitos: Etapa 04.

~~~text
idade = 21
idade = 22
# idade = "21"              # erro de tipo

contador: inteiro8 = 126
contador += 1               # 127, ainda inteiro8
# contador += 1             # falha definida ao tentar produzir 128
~~~

#### S03.3.2 Constantes

`constante` declara valor determinável durante compilação, e não uma variável com resultado de entrada que casualmente não muda.

~~~text
constante máximo: inteiro64 = 10_000
constante pi = 3.141592653589793
constante par = (1, "Ana")
~~~

- Inicializador: literais, constantes elegíveis, operações puras do núcleo, conversões escalares intrínsecas, formação de opcional/tupla/registro com componentes constantes. Não chamar funções de usuário arbitrárias, `ler`, funções com efeitos, ler arquivo/relógio/rede ou depender de variável mutável.
- Tipos de constante: escalares armazenáveis, texto imutável e opcionais/tuplas/registros de componentes recursivamente admitidos. Listas/mapas mutáveis, classes/recursos exclusivos e agregados que os contenham não são constantes deste recorte.
- O vínculo e suas partes são imutáveis, inclusive campo de registro constante. Criar variável copiável com seu valor permite atualizar a nova variável, não a constante.
- Avaliar com os mesmos tipos, larguras, arredondamentos e checagens de operações da linguagem. Falha de domínio/faixa/conversão durante avaliação obrigatória é diagnóstico de compilação. Uma constante já tipada não é "literal sem tipo": valor pequeno de `constante n = 1` não autoriza estreitamento implícito para inteiro8.
- Constantes de módulo não causam efeitos por importação (DEC-24). Ciclos e resolução de dependências de constantes/módulos serão formalizados na Etapa 05. Avaliador de compilação terá orçamento e erro controlado para limites de recursos, sem executar código arbitrário da máquina anfitriã.

Imutabilidade de vínculo obtido em execução pode ser estudada posteriormente; não redefinir `constante` para isso.

### S03.4. Inferência, literais e contexto

Usar ambiente Γ: `Γ ⊢ expressão ⇒ T` (inferir) e `Γ ⊢ expressão ⇐ T` (verificar contra tipo esperado). Tipo esperado vem de anotação, vínculo previamente tipado, componente/campo de agregado ou parâmetro de assinatura resolvida. Inferência/seleção de sobrecarga e instanciação genérica ficarão na Etapa 05.

#### S03.4.1 Materialização de literais

O lexer produz categoria e descrição, não largura. O frontend obtém o valor matemático exato (inteiro ou racional decimal) e materializa o tipo. Um literal simples pode estar agrupado e receber sinal unário diretamente antes do literal; distinguir no AST de um sinal aplicado a expressão composta, como `-2 ** 2`. Considerar valor com sinal para reconhecer o mínimo representável (`-2147483648` não exige armazenar primeiro sua magnitude positiva em inteiro32).

| Literal sem contexto | Tipo escolhido |
|---|---|
| Inteiro na faixa de inteiro32 | inteiro32 |
| Inteiro além de inteiro32 e na faixa de inteiro64 | inteiro64 |
| Inteiro fora de inteiro64 | Erro; solicitar tipo explícito representável, se houver |
| Literal com ponto decimal ou expoente | decimal64, RNE uma vez |
| verdadeiro / falso | booleano |
| Aspas simples | caractere |
| Aspas duplas | texto |
| ausente | Indeterminado sem tipo opcional esperado |
| Lista/mapa vazio | Indeterminado sem parâmetros esperados |

Não inferir natural espontaneamente. Um literal inteiro pode materializar qualquer inteiro/natural cujo domínio o contenha, ou decimal se seu valor inteiro for exatamente representável e finito. Literal decimal pode materializar decimal32 ou decimal64 por RNE uma vez; não materializa inteiro/natural implicitamente, mesmo se sua parte fracionária for zero. Contexto incompatível ou literal fora da faixa/exatidão requer diagnóstico; não alterar o tipo de destino.

~~~text
pequeno: inteiro8 = 127
população = 3_000_000_000
todos_bits: natural64 = 0xFFFFFFFFFFFFFFFF
temperatura: decimal32 = 0.1
# pequeno: inteiro8 = 128      # tipo não comporta literal
# contagem: inteiro = 3.0      # exige conversão explícita
~~~

#### S03.4.2 Operandos e resultado

1. Tipo de operando não literal é obtido independentemente do destino da expressão binária.
2. Se exatamente um dos operandos é literal numérico simples e o outro tem tipo numérico conhecido, tentar materializar o literal no tipo do outro quando a operação harmoniza domínios. Se não couber/não for compatível, usar o padrão do literal e prosseguir ao tipo comum. Dois literais sem contexto usam seus padrões individualmente. Não mudar tipo já estabelecido.
3. Escolher o tipo comum por domínio (seção 5). Se não houver candidato, erro. Comparações de inteiros têm a exceção matemática exata da seção 6.4.
4. Verificar o tipo de resultado contra o destino depois de resolver a operação. A anotação do resultado não retroage para promover operandos do cálculo. Não alargar automaticamente um cálculo depois de overflow.
5. Potência/deslocamentos tipam base e contagem/expoente independentemente; resultado tem tipo do operando esquerdo. Operadores lógicos não contextualizam números.

~~~text
compacto: inteiro8 = 7
resultado = compacto + 1      # inteiro8
outro = compacto + 200        # inteiro32
# compacto += 200             # sem estreitamento implícito

# A soma abaixo teria overflow entre dois inteiro32:
# grande: inteiro64 = 2_147_483_647 + 1
grande: inteiro64 = inteiro64(2_147_483_647) + 1
~~~

O contexto propaga-se estruturalmente para literais de lista, mapa, tupla, registro e opção quando seu tipo é conhecido; não muda regras dos operadores internos.

### S03.5. Conversões implícitas seguras

Converter valor já tipado implicitamente somente quando se preserva **todo o domínio** do tipo de origem ou se aplica uma injeção opcional (seção 9). O fato de o valor atual caber não autoriza estreitamento.

Inteiro para inteiro: inclusão de faixa. Natural pode passar a assinado de largura maior suficiente; assinado não passa a natural implicitamente. Decimais: binary32→binary64 é exato. Inteiro→decimal é permitido se a precisão binária abrange todos os inteiros do tipo (W-1 bits de magnitude para assinado, W bits para natural; os expoentes dos formatos previstos abrangem essas faixas). Não permitir decimal→inteiro implicitamente.

**Matriz completa de destinos implícitos numéricos, inclusive identidade:**

| Origem | Destinos permitidos |
|---|---|
| inteiro8 | inteiro8, inteiro16, inteiro32, inteiro64, decimal32, decimal64 |
| inteiro16 | inteiro16, inteiro32, inteiro64, decimal32, decimal64 |
| inteiro32 | inteiro32, inteiro64, decimal64 |
| inteiro64 | inteiro64 |
| natural8 | natural8, natural16, natural32, natural64, inteiro16, inteiro32, inteiro64, decimal32, decimal64 |
| natural16 | natural16, natural32, natural64, inteiro32, inteiro64, decimal32, decimal64 |
| natural32 | natural32, natural64, inteiro64, decimal64 |
| natural64 | natural64 |
| decimal32 | decimal32, decimal64 |
| decimal64 | decimal64 |

Identidade é permitida para demais tipos armazenáveis. Booleanos, caracteres e textos não são numéricos; não codificar, alocar ou analisar texto por conversão implícita. Não converter parametrizações diferentes de coleções/opcionais nem registros nominais distintos. Subtipagem de classes/interfaces será definida na Etapa 06.

**Tipo comum numérico para conjunto de tipos já resolvidos:** se todos assinados ou todos naturais, menor largura da família que contém todos; se mistura assinados e naturais, menor largura assinada que contém união das faixas; se algum decimal, testar primeiro binary32 e depois binary64 para todo o conjunto. Se nenhum candidato admite todas as conversões exatas, rejeitar. Exemplos: inteiro8+natural8 → inteiro16; inteiro32+natural32 → inteiro64; decimal32+inteiro32 → decimal64. Inteiro64+natural64 e inteiro64+decimal64 não possuem tipo comum aritmético sem perda de domínio.

### S03.6. Operadores, resultados e falhas numéricas

Preservar precedência e associação da DEC-22. Esta seção define tipos, resultados e falhas; ordem geral de avaliação, curto-circuito e efeitos serão Etapa 04.

#### S03.6.1 Inteiros e naturais

- `+`, `-` e `*`: resultado matemático exato no tipo comum inteiro; overflow se fora da faixa. Natural não dá volta em subtração.
- `/` com dois inteiros: quociente inteiro truncado em direção a zero. Divisor zero é falha; menor assinado dividido por -1 falha se quociente fora da faixa.
- `%`: resto inteiro a - trunc(a/b) × b, sinal do dividendo ou zero. Divisor zero falha. Menor assinado % -1 é **zero**; não materializar a divisão intermediária fora da faixa. Não há % decimal no núcleo.
- Prefixo `+` mantém número/tipo; prefixo `-` nega assinado ou decimal, verificando mínimo assinado e invertendo inclusive o sinal do zero real. Não negar natural já tipado: converter explicitamente para assinado adequado se representável. Sinal ligado diretamente ao literal segue seção 4.1.

~~~text
quociente = 5 / 2       # 2, inteiro32
fracao = 5.0 / 2        # 2.5, decimal64
resto = -5 % 2         # -1, inteiro32
~~~

Diferentemente da divisão verdadeira de Python, dividir dois inteiros na Tatá produz inteiro. Para resultado fracionário, escrever decimal ou conversão explícita. Não há operador // conforme DEC-22.

#### S03.6.2 Decimais e potência

`+`, `-`, `*` e `/` em tipo comum decimal: operar e arredondar conforme 2.2, exigir divisor não nulo antes de dividir e resultado finito. Não suprir precisão intermediária diferente que altere a semântica.

`**` exige base numérica e expoente **inteiro**, assinado ou natural, tipados independentemente. O resultado tem tipo da base. Expoente decimal é recurso fora do operador de núcleo; funções matemáticas futuras podem fornecê-lo com contrato explícito. Para base inteira exigir expoente não negativo. Para base decimal permitir expoentes negativos, mas zero elevado a expoente negativo gera falha por divisão por zero. Por convenção, 0 elevado a 0 é um no tipo da base.

Algoritmo semântico de referência, em pseudocódigo (não fonte Tatá):

~~~text
acumulador = 1 no tipo da base
fator = base
se base for decimal e expoente for negativo:
    fator = 1 / fator          # divisão arredondada e verificada
    contagem = magnitude matemática do expoente
senão:
    contagem = expoente        # exigir não negativo para base inteira
enquanto contagem > 0:
    se o bit menos significativo da contagem for 1:
        acumulador = multiplicação verificada(acumulador, fator)
    contagem = quociente inteiro de contagem por 2
    se contagem > 0:
        fator = multiplicação verificada(fator, fator)
resultado = acumulador
~~~

Não executar quadratura final desnecessária. Obter magnitude do expoente mínimo assinado sem negá-lo em seu próprio tipo limitado. Multiplicações/divisão têm precisão e checagem do tipo da base. Para expoente decimal negativo, inverter antes das multiplicações; esta regra não promete arredondamento único da potência matemática exata. `2 ** -3` é sintaticamente válido mas de domínio inválido (base inteira); `2.0 ** -3` retorna decimal 0.125.

#### S03.6.3 Operações de bits

| Operador | Regra |
|---|---|
| `&`, `\|`, `^` | Dois inteiros; tipo comum inteiro exato. Operar W bits e interpretar resultado no tipo comum. |
| `~` | Inverter os W bits de inteiro, mesmo tipo. |
| `<<` | Inteiro à esquerda, inteiro de qualquer largura à direita; contagem 0 a W-1. Multiplicação matemática por potência de dois, com faixa verificada no tipo esquerdo. |
| `>>` | Mesma regra de tipos/contagem; natural preenche zeros, assinado faz deslocamento aritmético (arredonda divisão por potência de dois para baixo). |

Não mascarar contagens e não autorizar comportamento indefinido para operandos negativos. Operações de bits são distintas de e/ou/não. Atribuições compostas conservam tipo do alvo ao verificar resultado, conforme 3.1.

#### S03.6.4 Comparações e lógica

- Qualquer par de inteiros assinados/naturais admite comparar valores matemáticos exatos, mesmo sem tipo comum aritmético. Não reinterpretar negativo como natural. Misturas inteiro/decimal exigem tipo comum exato ou materialização contextual válida, sem perda silenciosa.
- Decimais finitos com mesma largura ou largura promovida têm comparação numérica; +0 e -0 são iguais.
- Caracteres comparam código escalar; textos comparam sequência exata de escalares e ordem lexicográfica por escalares. Não aplicar normalização ou ordenação cultural implícitas.
- Booleanos só têm igualdade/desigualdade e operações `e`, `ou`, `não` de lógica booleana. Não há truthiness. A ordem de avaliação e curto-circuito serão Etapa 04.
- Tuplas, listas, dicionários, registros e opções do mesmo tipo canônico têm igualdade/desigualdade se os componentes pertinentes suportam igualdade. Listas/tuplas comparam posições; registros, seus campos; dicionários, pares por chave/valor, ignorando ordem de inserção. Não há ordenação relacional desses compostos no núcleo. Identidade/igualdade de classes fica para Etapa 06.
- Comparar opcional com literal `ausente` testa apenas etiqueta, inclusive se payload não oferece igualdade. Duas opções do mesmo tipo exigem igualdade de payload e comparam estados/valores. `ausente == ausente` sem contexto de tipo é ambíguo. Não desempacotar T implicitamente para comparar.

Operações de comparação retornam booleano. `verdadeiro == 1`, `não 0` e pares incompatíveis geram erro de tipos.

### S03.7. Conversões explícitas e texto

A gramática de chamadas é preservada. `Tipo(valor)` com um argumento para tipo escalar predefinido indica conversão intrínseca; construções de registro/classe não reinterpretam bytes. Resolução completa de nomes e assinaturas na Etapa 05.

#### S03.7.1 Conversões numéricas

**Exata verificada:** valores já tipados podem ser convertidos explícita e exatamente na faixa do destino, ou falham. Decimal→inteiro exige valor integral, não trunca; ambos os zeros reais tornam-se o inteiro 0. Inteiro→decimal e estreitamento real exigem valor concreto exatamente representável; sinais de zero são preservados entre reais.

Uma conversão numérica explícita recebendo diretamente **literal numérico simples** usa sua descrição matemática exata antes da materialização de tipo padrão. Literal inteiro→real exige exatidão; literal decimal→real arredonda uma vez no destino; literal numérico→inteiro/natural exige valor matematicamente integral na faixa. Assim `inteiro(5.0)` é válido, `inteiro(5.2)` falha. `decimal32(0.1)` materializa diretamente binary32; converter depois um decimal64 armazenado pode falhar se seu valor não é exatamente binary32. Literal fora do domínio de conversão explícita gera a falha da operação (não um valor corrompido).

**Perda deliberada verificada:**

- `aproximar::[decimal32](número)` ou `aproximar::[decimal64](número)`: arredondamento RNE explícito, permite perda de precisão mas exige finitude.
- `truncar::[inteiro ou natural concreto](valor_decimal)`: descartar fração rumo a zero e conferir faixa. Não saturar nem dar volta. Literal decimal simples usa valor exato descrito.
- `tentar_converter::[T](valor)`: realizar conversão escalar explícita ao tipo T; retorna opcional[T] presente ou ausente pela falha da própria conversão (precisão, faixa, formato, domínio escalar). Não oculta par de tipos não suportado, falha durante avaliação do argumento, falha de alocação ou outra falha. Converter após obter o argumento, salvo materialização de literal direto.

Nomes são predefinidos e a forma genérica usa ::[T]() da Etapa 02; não autorizar perda automaticamente por política `detalhar`.

~~~text
valor: inteiro64 = 120
compacto = inteiro8(valor)

numero = 0.1                        # decimal64
aproximado = aproximar::[decimal32](numero)
# decimal32(numero)                 # pode falhar por perda de precisão
parte = truncar::[inteiro](-5.9)     # -5
possivel = tentar_converter::[inteiro8](128) # opcional[inteiro8], ausente
~~~

#### S03.7.2 Texto, caractere e booleano

| Origem | Destino explícito | Contrato |
|---|---|---|
| texto | inteiro/natural | Analisar todo o texto como inteiro com sinal opcional adjacente, bases 0b/0o/0x ou base 10, _ conforme léxico, e faixa válida. |
| texto | decimal32/64 | Análise completa de base dez; sinal, ponto/expoente conforme léxico, também forma inteira de base 10; RNE e finitude. |
| texto | booleano | Somente "verdadeiro" ou "falso" com grafia canônica. |
| texto | caractere | Exatamente um escalar, sem recorte de espaços. |
| inteiro/natural | caractere | Validar faixa escalar, excluindo substitutos. |
| caractere | inteiro/natural | Código escalar; verificar destino. |
| caractere | texto | Texto UTF-8 de um escalar. |
| booleano | texto | "verdadeiro" ou "falso". |
| inteiro/natural | texto | Inteiro em base 10, sinal se negativo, sem agrupamento. |
| decimal32/64 | texto | Forma decimal canônica round-trip descrita abaixo. |

Texto→número/booleano admite retirar somente ASCII espaço (U+0020) e tab (U+0009) nas extremidades. Todo o restante deve ser reconhecido, sem conversão parcial, locale implícito, vírgula decimal, NaN, infinito ou sinal separado por espaço. Texto→inteiro exige escrita inteira: `inteiro("5.0")` falha. Texto→decimal é representação explícita arredondada, não estreitamento de real já tipado. Os pares não listados (por exemplo número↔booleano, real↔caractere direto, coleção→texto, opção→payload) não são conversões do núcleo; tentativa de conversão não os torna válidos.

**Forma textual real:** para finito não zero, escolher significando decimal inteiro positivo m sem zeros finais e potência decimal q de modo que RNE de sinal × m × 10^q reproduza os bits originais. Minimizar quantidade de dígitos significativos de m; entre candidatos mínimos, menor distância matemática ao valor, desempate por último dígito par e depois menor magnitude. Com expoente decimal normalizado entre -6 e 20 inclusive, usar forma fixa, acrescentando .0 se seria inteira; fora, forma científica normalizada com e minúsculo e expoente sem zeros à esquerda ou sinal + redundante. Zeros são "0.0"/"-0.0". Formatar com ponto ASCII, sem agrupamento. Este é contrato round-trip e não expansão exata de todos os dígitos binários. Locale e outras precisões de exibição são biblioteca (Etapa 09).

~~~text
idade = inteiro("25")
numero = decimal("1.75")
letra = caractere(0x00E7)
mensagem = texto(100)
teste = tentar_converter::[inteiro]("abc")
~~~

Assinaturas de `ler`, EOF e falhas de I/O são Etapa 04; exemplos acima usam textos sem presumir resultado de ler ainda indefinido.

### S03.8. Textos e coleções

#### S03.8.1 Texto e unidades explícitas

`tamanho(valor)` retorna **natural64**: número de escalares em texto, elementos em lista/tupla, pares em dicionário. `tamanho_bytes(texto)` retorna natural64 de bytes UTF-8. "Tatá" tem 4 escalares e 5 bytes. Comprimentos, capacidade e multiplicação por tamanho de elemento precisam de verificações de faixa/alocação; resposta a exaustão na Etapa 08.

Texto é imutável; `texto + texto` concatena. Não concatenar número ou caractere implicitamente (usar texto(valor) ou I/O). `texto[i]` retorna caractere pela posição escalar base zero, não byte/grafema; índice negativo ou além do comprimento falha. `texto.obter(i)` retorna opcional[caractere] com ausência se fora dos limites. Acesso por posição escalar pode ser O(n) sem índice auxiliar, e não promete acesso aleatório constante. Não escrever por índice/byte; travessia eficiente e grafemas serão tratados em fluxo/biblioteca.

~~~text
mensagem = "Tatá"
letras = tamanho(mensagem)
bytes = tamanho_bytes(mensagem)
última = mensagem[3]
~~~

As operações predefinidas abaixo são contratos de tipos mínimos; não novas palavras-chave. Implementações e resolução pelas etapas 05, 08–09.

#### S03.8.2 Lista

`lista[T]`: sequência ordenada dinâmica e homogênea, um tipo armazenável T fixo. Meta de elementos escalares em armazenamento contíguo sem encaixotamento obrigatório, sujeita à implementação segura.

~~~text
nomes = ["Ana", "Bia"]
notas: lista[inteiro16] = []
notas.adicionar(10)
notas.adicionar(8)
notas[0] = 9
~~~

| Operação | Resultado / efeito |
|---|---|
| lista[i] | T; leitura verificada |
| lista[i] = valor | Substituir posição existente, valor compatível com T |
| lista.adicionar(valor) | Acrescentar ao fim; retorno vazio |
| lista.remover_em(i) | Remover posição existente preservando ordem restante; retornar T |
| lista.obter(i) | opcional[T]; presença se válida, ausência se fora de faixa |

Índice inteiro ou natural de qualquer largura: checar matematicamente 0 ≤ i < tamanho antes de convertê-lo a índice de máquina ou acessar memória. Não há índices negativos a partir do fim, nem crescer lista ao atribuir índice fora de faixa. Operações mutáveis exigem local de valor mutável válido.

#### S03.8.3 Dicionário

`dicionário[K,V]`: mapa homogêneo em chave e valor, dois parâmetros armazenáveis. Chaves admissíveis no núcleo 1.0: tipos inteiros/naturais, booleano, caractere e texto. Não usar decimais, opções, coleções, registros ou objetos como chaves; outras chaves exigirão contrato futuro de igualdade/hash.

~~~text
agenda: dicionário[texto, inteiro] = {}
agenda["Ana"] = 21
agenda["Bia"] = 22
idade = agenda["Ana"]
talvez = agenda.obter("Carlos")
~~~

- Literal de mapa analisa pares chave:valor. Chave de mesmo valor após conversão é duplicação inválida: construção falha, não sobrescrever. Avisar quando previsível estaticamente; não depender de build.
- `mapa[chave]` lê V, falha se chave inexistente. `mapa[chave] = valor` insere ou atualiza. Operação composta sobre chave inexistente não cria padrão.
- `mapa.obter(chave)` retorna opcional[V]; `mapa.remover(chave)` remove e retorna opcional[V], ausente se inexistente.
- Ordem **lógica de inserção**: inserir chave nova/reinserida no fim; atualizar existente mantém posição; remover mantém ordem restante. Hash/layout físicos ficam para implementação. Igualdade compara pares ignorando a ordem; Etapa 04 definirá forma de percorrer.
- Identidade de chave deve ser estável; não fornecer escrita que modifique sua identidade em lugar ou ponteiro para armazenamento interno. Mutação exige valor mutável.
- Valores opcionais no mapa distinguem ausência de chave de presença de entrada com valor ausente (opção aninhada).

#### S03.8.4 Tuplas e inferência de coleções

`tupla[T1,...,Tn]` (n ≥ 1): produto heterogêneo ordenado, estruturalmente imutável. `(x)` agrupa; `(x,)` é tupla unitária; `()` não é literal. Vínculo mutável pode receber nova tupla de mesmo tipo. Leitura por **índice inteiro constante na compilação**, base zero, determina o tipo estático da posição; índice de tupla fora da faixa é erro semântico. Não escrever posição de tupla nem tratar extração por valor como caminho mutável da tupla.

~~~text
par = ("Ana", 21)        # tupla[texto,inteiro32]
nome = par[0]
idade = par[1]
unitaria = (10,)
~~~

Regras determinísticas de inferência:

1. Com tipo de composto esperado, fornecer contexto estrutural a cada componente/elemento; isso resolve vazios, ausentes, larguras e compostos internos.
2. Sem tipo esperado, lista não vazia infere cada elemento autonomamente. Todos iguais → mesmo tipo; todos numéricos → tipo comum de todo o conjunto (sem dependência da ordem). Sem união válida → anotar ou converter. Dicionário faz isso independentemente para chaves/valores e verifica tipo de chave.
3. Tupla sem contexto infere cada posição independentemente, sem unir tipos diferentes.
4. Vazios/ausentes, inclusive aninhados, precisam de contexto; não fazer busca global ou dedução pelo primeiro/vizinho. Mistura de opcional[T] e T requer anotação da lista de opcionais para aplicar as injeções explicitamente.
5. Coleções já tipadas são invariantes. Construir nova coleção com conversões deliberadas de elementos ao mudar seu tipo.

~~~text
valores = [1, 2, 3]
mistos = [1, 2.5]                    # lista[decimal64]
compactos: lista[inteiro8] = [1, 2]
talvez: lista[opcional[inteiro]] = [1, ausente]
matriz: lista[lista[inteiro]] = [[1], []]
~~~

`a = []`, `a = [1, ausente]`, `b = [[1], []]` sem tipo esperado são ambiguidades de inferência. `[1, "um"]` não forma lista homogênea inferida; usar tupla ou conversão deliberada.

#### S03.8.5 Semântica por valor

Escalares, texto, opções, listas, mapas, tuplas e registros são tipos por valor. Para valores copiáveis, atribuição preserva valor lógico do original: atualizar novo vínculo não altera o conteúdo original por compartilhamento interno invisível.

~~~text
a = [1, 2]
b = a
b[0] = 9
# Resultado lógico: a[0] continua 1; b[0] vale 9
~~~

Não exigir cópia física de todos os bytes: compartilhamento imutável, transferência comprovadamente não observável, cópia sob escrita ou otimizações equivalentes serão avaliadas na Etapa 08. Não fazer vínculo ainda necessário tornar-se inválido. Copiar referência controlada de futura classe com identidade não clona objeto; Etapas 06–08 definirão identidade e vida. Recursos exclusivos não copiáveis exigirão transferência válida ou rejeição; operações que retornam/extraem valores devem respeitar copiabilidade e segurança. Inspecionar custos reais conforme DEC-09.

### S03.9. Opcional e ausência

`opcional[T]` é soma discriminada de ausente ou presente(v), T armazenável. Ausência não é nulo, zero, vazio textual, falso ou `vazio`. Não há payload ativo de T na ausência.

~~~text
apelido: opcional[texto] = ausente
apelido = "Ana"
resultado = presente(42)
~~~

- `ausente` requer tipo opcional esperado. Injeção implícita de T em opcional[T], ou conversão base exata seguida de **uma** injeção. Identidade do opcional preserva sua etiqueta.
- Não converter opcional[A] a opcional[B] por mudar payload, nem desempacotar/multiplicar camadas automaticamente. Um valor já exatamente do tipo interno de opção aninhada pode ser envolvido uma vez.
- `presente(valor)` constrói opção, com contexto do tipo interno quando conhecido. `presente::[T](valor)` fixa T. Sem contexto, inferir argumento autonomamente.
- `presente::[opcional[inteiro]](ausente)` distingue presença de ausência interna de `ausente` externo. Em contexto de opção aninhada, literal ausente referencia a etiqueta mais externa.
- `x = ausente` em primeiro vínculo sem tipo é erro.

| Operação | Resultado |
|---|---|
| presente(T) / presente::[T](T) | opcional[T] presente |
| tem_valor(opcional[T]) | booleano, testa etiqueta |
| valor_ou(opcional[T], T) | T; presente ou alternativa de tipo T |
| obter_valor(opcional[T]) | T se presente, falha definida se ausente |

`valor_ou` recebe alternativa como argumento normal de valor, não uma função preguiçosa. Ordem de avaliação na Etapa 04. `tem_valor` não torna opcional automaticamente um T; conservar checagem de obter_valor salvo prova válida.

~~~text
apelido: opcional[texto] = ausente
mostrar(valor_ou(apelido, "Visitante"))

apelido = "Ronalde"
se tem_valor(apelido):
    mostrar(obter_valor(apelido))
~~~

Não confundir ausência de informação com falha do sistema. Erros recuperáveis e propagação serão Etapa 08; tentar_converter usa opção para tentativa esperada de conversão.

### S03.10. Registros de dados

`registro` é produto nominal por valor de campos nomeados, sem exigir classes, métodos ou herança.

~~~text
registro Ponto:
    x: decimal
    y: decimal = 0.0

origem = Ponto(2.0)
cópia = origem
cópia.x = 3.0
# origem.x = 2.0; cópia.x = 3.0
~~~

Campos distintos têm tipo explícito armazenável; não são lidos antes de inicialização. Construção Nome(argumentos posicionais) associa campos pela ordem. Exigir todos os campos obrigatórios; campos com padrão são um **sufixo** da declaração, com expressões constantes elegíveis sem efeitos ou dependência da instância (resolução de constantes existentes na Etapa 05). Omitir só argumentos finais com padrão. Não inventar zero ou ausência. Excesso/insuficiência de argumentos, tipos incompatíveis e duplicação de campos são erros. Campos acessíveis em membro de registro válido; escrita de campo exige lugar mutável. Constante de registro não pode ser modificada.

Um marcador sem campos admite um único valor, pela construção abaixo:

~~~text
registro Marca:
    passar
marca = Marca()
~~~

Registros genéricos usam a forma da Etapa 02; parâmetros, instanciação e requisitos serão Etapa 05.

Rejeitar ciclo de dependência de **tamanho inline**, como A contendo A diretamente ou dentro de tupla/opcional que contenha A. Coleção dinâmica (como lista[A]) quebra dependência inline, sem autorizar ciclos de vida/propriedade inválidos. Relações de referência de classe e layout de handles ficam nas próximas etapas.

### S03.11. Representação canônica e Tatá IR

**Fechamento:** layouts dinâmicos, intervalo, referências, falha, alinhamentos e ownership obedecem a S08 e C04. As regras preliminares desta seção de escalares e agregados não substituem o fechamento específico.

Separar tipo lógico, layout de referência e representação otimizada. A linguagem segura observa os contratos de valor, não bytes de preenchimento. Não há ABI pública congelada ou serialização implícita por cópia de memória.

- Escalares: tamanhos/alinhamentos de 2.1.
- Tupla/registro de campos de layout conhecido: ordem declarada de campos, alinhar cada offset para múltiplo do alinhamento do campo, completar tamanho final para múltiplo do maior alinhamento. Marcador vazio tem slot canônico de 1 byte.
- Opcional de payload fixo: etiqueta canônica de um byte (0 ausente, 1 presente), payload em offset alinhado, tamanho final completado para alinhamento do payload. Na ausência, conteúdo do slot não constitui T ativo: não ler, comparar ou descartar como valor.
- Textos, listas, mapas e compostos dependentes de seus layouts: handles, capacidade, metadados de posse, alocação e compartilhamento **pendentes da Etapa 08**. Payload útil de texto é sequência UTF-8; meta de lista de escalares é largura do tipo × número de elementos, além de capacidade/overhead. Não confundir payload com consumo total.
- Empacotamento, representação por nicho e outras opções só quando preservam tipo, estados e checagens. Detalhamento (Etapa 07) não pode criar representação inválida nem desabilitar segurança.

| Layout canônico de exemplo | Tamanho (bytes) | Alinhamento |
|---|---:|---:|
| booleano | 1 | 1 |
| opcional[booleano] | 2 | 1 |
| opcional[inteiro] | 8 | 4 |
| opcional[decimal] | 16 | 8 |
| tupla[inteiro16,booleano] | 4 | 2 |
| tupla[booleano,inteiro64,caractere] | 24 | 8 |
| registro Ponto com dois decimal64 | 16 | 8 |
| lista[inteiro], texto, opcional[texto] | Pendente | Pendente |

Valores calculados pela regra de referência, não medição do compilador futuro.

Tatá IR deve registrar tipo canônico da expressão e do vínculo, materialização do literal, operações com largura, promoções exatas, conversões e aproximação/truncamento, injeção e teste de etiqueta, verificações de faixa/overflow/domínio/índice e motivos com posições no fonte. Contrato de composição, movimento e cópia aplica-se igualmente.

~~~text
forma simples:   contador = 5
forma explícita: contador: inteiro32 = 5

Tatá IR semântica (projeção conceitual comum):
  declarar contador: inteiro32 = materializar_inteiro(5, inteiro32)
~~~

Especificar tipo já inferido produz a mesma IR semântica. Tipo explicitamente diferente altera faixa/custo/falhas permitidos pelo contrato, não cria dois dialetos. Políticas de detalhe e inspeção serão definidas na Etapa 07.

### S03.12. Diagnósticos e falhas definidas

Erros E são diagnósticos de compilação, e F falhas de operação na avaliação. Esta etapa não determina se as falhas interrompem processo, são capturáveis ou como se propaga erro; Etapa 08 tratará esses mecanismos.

| Código proposto | Condição típica |
|---|---|
| TATA-E0301 | Tipo inválido/indefinido, aridade, uso de vazio em valor |
| TATA-E0302 | Inferência insuficiente (ausente, lista/mapa vazio sem tipo) |
| TATA-E0303 | Tipo ou par de conversões incompatível |
| TATA-E0304 | Literal não representável no tipo exigido |
| TATA-E0305 | Nome não inicializado, declaração repetida ou inválida |
| TATA-E0306 | Constante/impossibilidade de avaliação constante ou mutação de constante |
| TATA-E0307 | Operação incompatível ou tipo comum inexistente |
| TATA-E0308 | Índice de tupla inválido ou não constante |
| TATA-E0309 | Tipo de chave de dicionário não admitido |
| TATA-E0310 | Registro/campo/padrão/construção/ciclo inline inválido |
| TATA-F0301 | Overflow inteiro ou resultado real arredondado não finito |
| TATA-F0302 | Divisão/resto por zero |
| TATA-F0303 | Falha de conversão explícita de valor/dado/faixa/precisão |
| TATA-F0304 | Domínio inválido de expoente ou deslocamento |
| TATA-F0305 | Índice dinâmico fora dos limites |
| TATA-F0306 | Obtenção de payload ausente |
| TATA-F0307 | Chave inexistente em leitura exigida |
| TATA-F0308 | Chave duplicada ao construir mapa |

Erros E independem de perfil e da previsão de execução. Operação corretamente tipada com condição F inválida falha **se avaliada**. Avaliação obrigatória de constante/default que falha é erro de compilação com indicação do F causal. Em código comum, diagnosticar falhas previsíveis educativamente (advertência/rastreamento) e conservar falha definida se operação for atingida. Não alterar alcance, curto-circuito ou aceitação arbitrariamente por nível de otimização.

Exemplo pretendido (não saída de compilador existente):

~~~text
erro [TATA-E0304]: literal 128 não cabe em inteiro8
  arquivo: exemplo.tata, linha 1
  motivo: inteiro8 representa números de -128 a 127
  sugestão: se precisa de 128, use inteiro16 ou um tipo maior
~~~

Fronteiras de backend (obrigações para implementação futura):

- Checar ou provar divisores, faixa, deslocamentos, conversões e índices **antes** da operação nativa perigosa. Divisão/resto assinados em LLVM têm casos de comportamento indefinido; o resto mínimo % -1 da Tatá deve ser tratado como zero antes de baixar ao backend. Conversão real→inteiro sem validação pode produzir valor poison. Não assumir que LLVM fornece as verificações Tatá.
- Não inserir hipóteses de ausência de overflow, flags de fast-math, casts ou acessos inválidos para cumprir metas. Remover checagem só por prova válida. Respeitar arredondamento estrito, subnormais e preservação de falhas entre perfis.
- Validar cálculo de tamanho de alocação, layout, comprimento de texto e capacidade. Resposta a exaustão, política de propriedade/tempo de vida e desempenho nativo serão definidos e medidos em Etapa 08 e implementação.


---

## S04 — Entrada, saída, efeitos e fluxo

**Origem:** Tata_Etapa_04_Entrada_Saida_Controle_v0.4.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S04.1. Entrada, saída e interface fundamental

As formas `mostrar(...)` e `ler(...)` são chamadas de operações predefinidas, não palavras-chave; mantêm a gramática da Etapa 02. São introduzidos os nomes auxiliares `escrever` e `ler_opcional` para uma escrita sem quebra e leitura com EOF explícito. Não há novo token ou produção.

| Operação de referência | Argumentos | Resultado |
|---|---|---|
| mostrar | Zero ou mais valores de tipos formatáveis | vazio; saída com LF lógico final |
| escrever | Zero ou mais valores de tipos formatáveis | vazio; saída sem LF acrescentado |
| ler | Nenhum, ou um prompt de tipo texto | texto; fim de entrada sem linha é falha |
| ler_opcional | Nenhum, ou um prompt de tipo texto | opcional[texto]; somente EOF sem linha é ausência |

Mostrar/escrever admitem valores heterogêneos por serem **intrínsecas de aridade conhecida na chamada**, verificadas pelo compilador. Isso não introduz funções variádicas de usuário na gramática nem antecipa sobrecarga de funções (DEC-26 e Etapa 05). Ler aceita somente as duas aridades declaradas. Argumento de prompt não textual é incompatível. Chamadas sem resultado podem ser instruções, mas vazio não é valor armazenável ou formatável.

~~~tata
nome = ler("Qual é o seu nome? ")
mostrar("Olá,", nome)

escrever("Resultado: ")
mostrar(10)
~~~

Não ocultar conversões numéricas na leitura: ler retorna texto, e o autor aplica a conversão permitida na Etapa 03. Para entrada não confiável, usar tentativa explícita de conversão.

~~~tata
entrada = ler_opcional("Digite um inteiro: ")

se tem_valor(entrada):
    numero = tentar_converter::[inteiro](obter_valor(entrada))
    se tem_valor(numero):
        mostrar("Número:", obter_valor(numero))
    senão:
        mostrar("Número inválido")
senão:
    mostrar("Fim da entrada")
~~~

Essa escolha preserva a escrita de programas simples que usam ler como texto nas etapas anteriores e acrescenta tratamento explícito de EOF sem converter toda leitura em opcional obrigatória.

### S04.2. Saída: mostrar e escrever

#### S04.2.1 Sequência lógica e formatação

1. Fazer a análise estática de todos os argumentos: exigir tipos formatáveis e não vazio.
2. Avaliar argumentos uma única vez, da esquerda para a direita, antes de iniciar a emissão da chamada externa. Cada argumento conserva o valor lógico obtido quando avaliado (contrato de valor DEC-46). Se outro argumento modificar um vínculo usado anteriormente, não reavaliar o primeiro.
3. Formatar valores na ordem obtida, sem chamar funções arbitrárias de usuário. Inserir exatamente um espaço ASCII U+0020 entre argumentos, mesmo que um texto contenha espaço inicial/final. Sem separador antes/depois.
4. Mostrar acrescenta exatamente um LF lógico (U+000A). Escrever não acrescenta LF. Mostrar() produz uma linha vazia; escrever() não acrescenta caracteres. Uma quebra já contida no texto não substitui a quebra final de mostrar.
5. Concluir entrega dos dados ao adaptador de saída e solicitar flush antes de retornar vazio. Flush de stream não promete persistência física de disco.

~~~tata
mostrar("Nome:", "Ana")
mostrar("Idade:", 21)
escrever("A")
escrever("B")
mostrar("C")
mostrar()
~~~

Saída lógica prevista (inclui quebra final vazia):

~~~text
Nome: Ana
Idade: 21
ABC

~~~

Exemplos antigos com mostrar("Olá, ", nome) eram ilustrações antes de fechar o contrato. Agora o espaço literal é preservado e soma-se ao separador: com nome Ana, haverá dois espaços. A escrita indicada para um único espaço é mostrar("Olá,", nome). Não remover caracteres do texto silenciosamente.

#### S04.2.2 Tipos formatáveis do núcleo

| Tipo | Representação definida |
|---|---|
| texto ou caractere isolado | Conteúdo textual bruto, sem aspas |
| inteiro/natural | Forma base dez da conversão textual da Etapa 03 |
| decimal32/64 | Forma decimal canônica de round-trip da Etapa 03, com ponto e sinal de zero |
| booleano | verdadeiro ou falso |
| opcional[T] | ausente, ou presente(representação de T) |
| lista[T] | [elemento, elemento, ...], na ordem lógica |
| tupla[T,...] | (elemento, elemento, ...); vírgula final na unitária |
| dicionário[K,V] | {chave: valor, ...}, em ordem de inserção |
| registro | Nome(campo: valor, ...), na ordem de declaração |
| intervalo[T] | intervalo(início, fim, passo), sem materializar elementos |

Tipos compostos devem ter componentes formatáveis recursivamente. Em posições aninhadas, texto tem aspas duplas e caractere aspas simples. Escapar a aspa delimitadora, barra invertida, LF, CR, TAB e U+0000 com os escapes da Etapa 02; outros Cc, Bidi_Control, U+FEFF e separadores U+2028/U+2029 por `\u{HEX}` (dígitos hexadecimais maiúsculos, sem preenchimento desnecessário). Outros escalares são preservados. Texto isolado continua bruto, inclusive controles validamente codificados; um terminal pode interpretá-los visualmente. A Tatá não os executa como comando de shell. Logs/formatos explícitos de escape para dados não confiáveis são biblioteca futura.

A representação de registro usa o nome simples declarado, sem qualificação ou argumentos genéricos, como C05. O tipo falha é formatável com sete campos em ordem e escapes de composto (C04/C05). Saída de compostos é representação de exibição, não formato de serialização, de layout bruto ou garantia de fonte válida. Não usar endereço de memória como representação padrão de objeto/handle. Tipos com identidade, recursos ou classes terão regras de formato na Etapa 06/09; até lá, não tratá-los arbitrariamente como texto. Esta operação de saída não amplia o conjunto de conversões implícitas ou a conversão escalar texto(...) da Etapa 03.

~~~tata
dados = ("Ana", 21)
agenda = {"Ana": 21, "Bia": 22}
apelido: opcional[texto] = ausente
mostrar(dados, agenda, apelido)
mostrar(presente("Ana"))
~~~

Saída lógica:

~~~text
("Ana", 21) {"Ana": 21, "Bia": 22} ausente
presente("Ana")
~~~

#### S04.2.3 Erros de saída e custos

Se a avaliação de argumento falhar, não iniciar emissão da própria chamada mostrar/escrever; efeitos de argumentos já avaliados podem ter ocorrido. Depois de começar a emissão, falhas de formatação/recursos, transporte ou flush podem deixar prefixo já escrito, inclusive bytes de uma sequência multibyte em caso de falha de transporte. Não prometer atomicidade nem reverter stdout. Não repetir toda a linha em caso de escrita parcial; avançar somente a parte ainda não entregue. Falta de progresso ou erro de transporte deve se tornar TATA-F0404, e não sucesso ou espera infinita.

O contrato permite formatação/emissão por partes após avaliação de argumentos sem duplicar grandes buffers de texto. Capacidade, overflow de tamanhos, alocação e liberação são verificáveis (Etapa 08). Flush por chamada favorece previsibilidade e prompts interativos, mas tem custo; medir I/O separadamente do desempenho computacional. Otimizações não podem mover saídas através de efeitos observáveis.

### S04.3. Leitura de linhas, EOF e codificação

#### S04.3.1 Prompt e ordem

Em ler(prompt) ou ler_opcional(prompt), avaliar o prompt textual uma vez. Escrever seus caracteres exatamente como fornecidos, sem separador ou quebra adicional. Solicitar flush de stdout **antes** de iniciar leitura. Ler sem prompt também solicita flush. Falha de avaliação do prompt ou de escrita/flush impede leitura. Não substituir silenciosamente erro por ausência.

#### S04.3.2 Unidade de leitura

A operação lê uma linha lógica do fluxo de entrada. LF encerra linha; quando imediatamente antecedido por CR, retirar exatamente esse CR junto com LF. Não remover outros CR, espaços, tabulações, NUL, BOM de dados ou caracteres Unicode. Não normalizar NFC de conteúdo. Essa regra de dados é distinta da normalização de terminadores/BOM de fonte da Etapa 02.

| Estado da entrada | ler() | ler_opcional() |
|---|---|---|
| Linha válida não vazia | texto da linha | presente(texto) |
| LF ou CRLF sem conteúdo | texto vazio | presente("") |
| EOF após conteúdo não terminado | entregar última linha válida uma vez | presente(última linha) |
| EOF antes de qualquer conteúdo pendente | F0401 | ausente |
| Erro de transporte | F0402 | F0402 |
| Codificação da linha inválida ou truncada | F0403 | F0403 |

EOF é indicação de término do adaptador, não uma sequência textual reservada. Não usar entrada vazia, "ausente", U+001A ou U+0000 como EOF por convenção do núcleo. Atalhos/edição/eco do console são responsabilidade da adaptação ao SO; a indicação de término não se confunde com dados válidos. Chamadas posteriores sobre fluxo encerrado continuam indicando fim enquanto ele não for reaberto por mecanismo futuro.

Montar linha mesmo que CRLF ou caracteres multibyte venham divididos em leituras. Ao detectar linha inválida terminada, consumir até seu terminador e informar F0403, sem devolver texto parcial nem substituir por U+FFFD. Uma falha de transporte no meio de uma linha não entrega o prefixo como linha válida nem promete rollback da fonte. Recuperação de falhas e limite de memória da linha são tratados nas Etapas 08–09. Entrada deve ter checagens de capacidade e não truncar linha para fingir sucesso.

~~~tata
primeira = ler_opcional()
se tem_valor(primeira):
    mostrar(obter_valor(primeira))
senão:
    mostrar("Entrada encerrada")
~~~

Exemplos de conversões e tentativas continuam seguindo DEC-42: tentar_converter não captura erro ao avaliar um argumento ler(). Para evitar EOF como falha, escolher ler_opcional primeiro e verificar a etiqueta.

#### S04.3.3 Contrato do adaptador Windows x64

Definir stdout/stdin como fluxos lógicos de texto independentes de codepage ou localidade. O stderr é destino de diagnósticos do compilador/runtime; não há novo comando de saída de erro nesta etapa.

| Destino/origem | Codificação e tratamento |
|---|---|
| Console nativo | Usar operações Unicode largas do Windows (ReadConsoleW/WriteConsoleW), decodificar UTF-16 estritamente e codificar escalares com comprimentos explícitos. |
| Arquivo/pipe redirecionado | Usar operações de bytes apropriadas (ReadFile/WriteFile ou camada equivalente). Entrada UTF-8 estrita; saída UTF-8 sem emissão automática de BOM. |
| Conversão UTF-8/UTF-16 | Rejeitar sequências inválidas, não substituí-las silenciosamente. Manter estado entre fragmentos. |

As APIs largas de console não são usadas indiscriminadamente em handles redirecionados. O adaptador selecionará o tipo real de fluxo por mecanismo suportado no Windows. Usar conversão Unicode estrita (por exemplo, flags de validação nos conversores Win32 quando aplicáveis) e comprimento explícito para não perder NUL. Restaurar configurações de console eventualmente modificadas; não depender de alterar a codepage global.

Saída redirecionada mantém os bytes UTF-8 da sequência lógica, inclusive LF. No console nativo, o adaptador converte LF lógico sem CR anterior em CRLF para exibição, conserva CRLF já existente e mantém estado do último caractere lógico entre chamadas/fragmentos; não produzir CR duplicado. A imagem renderizada pelo terminal não é o contrato binário de um arquivo redirecionado. A semântica interna e testes de texto usam o fluxo lógico.

Os adaptadores e as garantias para Windows são especificados, **não validados em execução nativa**. Testes futuros incluirão console/terminal, redirecionamento, pipes, UTF-16 com substitutos, UTF-8 inválido e erros de handles. Referências no final sustentam as capacidades das APIs, não certificam a implementação.

### S04.4. Ordem de avaliação e efeitos

A Tatá tipa todas as expressões/instruções, inclusive ramos ou operandos que não serão executados. Não ocultar erro E por otimização ou curto-circuito. Operações tipadas com falha F só falham quando sua avaliação ocorre (DEC-49), exceto avaliação obrigatória de constantes/rótulos que produz diagnóstico de compilação.

| Construção | Ordem semântica |
|---|---|
| Operador binário comum | Avaliar esquerdo, depois direito, depois operação; cada um uma vez |
| Prefixo | Avaliar operando uma vez |
| Membro, índice, chamada | Avaliar receptor/chamável e seletores/argumentos da esquerda para direita; resolver tipo estaticamente |
| Chamada ordinária ou intrínseca | Avaliar argumentos na ordem escrita antes de invocar; sem reavaliação |
| Lista/tupla/construção de registro | Componentes/argumentos na ordem escrita; completar campos constantes de acordo com DEC-47; não publicar composto incompleto |
| Literal de mapa | Por par, avaliar chave e convertê-la, verificar duplicação antes de avaliar valor; depois valor e próximo par |
| Atribuição | Resolver lugar e sua estabilidade antes do RHS quando já existe; validar e só efetivar após sucesso, conforme seção 5 |
| e/ou | Esquerdo primeiro e direito somente se necessário, conforme 4.1 |

Falha no primeiro elemento de uma sequência avaliada impede os restantes. Efeitos anteriores permanecem; a linguagem não é transacional em relação a I/O ou chamadas.

Em mapa duplicado, mesmo se previsível, evitar a avaliação do valor do par duplicado na execução. Não publicar mapa parcial. Todas as chaves/valores continuam semanticamente verificados. Checagem deve anteceder uso perigoso. Estratégias de otimização podem juntar operações apenas preservando efeitos, falhas e resultados.

#### S04.4.1 Curto-circuito

`A e B`: avaliar A, e se falso retornar falso sem avaliar B; caso verdadeiro avaliar B uma vez. `A ou B`: avaliar A, e se verdadeiro retornar verdadeiro sem avaliar B; caso falso avaliar B uma vez. `não A` avalia A uma vez e inverte. Todos os operandos são estaticamente booleano, mesmo se B for pulado.

~~~tata
divisor = 0
se divisor != 0 e 10 / divisor > 1:
    mostrar("Divisão permitida")
senão:
    mostrar("Sem divisão")
~~~

A divisão só é avaliada quando a guarda permite. O compilador não deve antecipá-la nem trocar e/ou por operações sem curto-circuito. Operadores de bits não usam essa regra.

Avaliação constante usa o mesmo curto-circuito para operações puras, e falha não atingida não é computada. Porém o **conjunto admissível** de expressões constantes da Etapa 03 não é ampliado: não pôr ler, I/O ou outro efeito dentro de operando pulado de constante. Todo operando ainda precisa ser tipado e elegível.

~~~tata
constante seguro = falso e (1 / 0 == 0)
mostrar(seguro)
~~~

Resultado definido falso, porque divisão não é avaliada nesta expressão pura. O caso com primeiro operando verdadeiro exige a avaliação e a divisão por zero causa erro na constante. Valor_ou, ao contrário de e/ou, tem alternativa como argumento normal: avaliar também alternativa antes da seleção mesmo se opção presente, preservando DEC-43.

### S04.5. Atribuições com lugar estável

Preservar tipo fixo, inicialização obrigatória e mutabilidade DEC-39. Introdução por nome inexistente, ou declaração explícita, verifica e avalia seu inicializador no ambiente anterior à criação. Atribuição a lugar existente segue:

1. Resolver receptor/base e seletores de membro/índice uma única vez na ordem escrita. Obter **identidade lógica estável** do lugar, proteger raiz/ancestrais pertinentes antes de avaliar seletores capazes de causar efeitos. Verificar que lugar é mutável, tipo e limites são válidos.
2. Para composta, ler valor anterior uma vez. Para simples não exigir valor anterior do destino final se for nova entrada permitida de mapa. Chave inexistente em composta falha antes de avaliar RHS; simples ainda não insere.
3. Avaliar lado direito uma vez, fazer cálculo/conversões verificadas (DEC-38–44) e validar resultado ao tipo do lugar.
4. Somente após sucesso efetivar a atualização e encerrar a reserva. Se falhar, não modificar o lugar pela atribuição pendente; não reverter efeitos independentes de outras expressões já concluídas.

A reserva é **contrato semântico de estabilidade**, não exigência de lock, ponteiro persistente ou GC. Permitidas leituras do mesmo lugar e mudanças de lugares lógicos distintos, inclusive cópias independentes que compartilhem backing físico sob mecanismo seguro. Não permitir que outra mutação/revinculação torne o lugar reservado/um ancestral inválido durante a avaliação. Uma tentativa dinâmica de mutação conflitante produz F0407 antes de invalidar o lugar. Uso estaticamente inválido continua erro de mutabilidade/segurança; análises de propriedade e guardas para alias de objeto serão Etapas 06–08. Não manter endereço cru atravessando chamadas que possam alterar armazenamento.

~~~tata
a = [1, 2]
a[0] = a[1]
a[0] += 3
mostrar(a)
~~~

Métodos intrínsecos mutáveis de coleções também avaliam receptor uma vez e exigem lugar válido/estável durante avaliação de argumentos e atualização. Não tratar temporário ou constante como variável mutável. Esta etapa não define a ABI de métodos/objetos; a Etapa 08 decidirá implementação sem overhead quando a estabilidade for comprovada.

### S04.6. Escopos de controle e execução

O arquivo de entrada executa instruções de topo em ordem textual; declarações/importações não geram execução arbitrária de topo (DEC-24). O término normal alcança saída de sucesso (código 0); falhas, terminadores excepcionais e códigos adicionais do runtime serão tratados na Etapa 08. O ponto de entrada sintético não permite retornar no topo como se fosse função de usuário.

Blocos de condições, casos, laços e detalhamento introduzem escopo léxico de instruções. Uma declaração nova é visível depois de inicializada até o fim de seu bloco; não vaza para irmãos ou para fora. Uma atribuição simples a vínculo visível modifica-o segundo DEC-39. Declaração explícita em bloco interno pode sombrear intencionalmente vínculo externo (não no mesmo escopo; nomes protegidos pela regra do prelude não são redefiníveis). Cada iteração inicia novo escopo; saídas normais/abruptas encerram-no. Etapa 05 completa resolução de nomes, símbolos de módulo e parâmetros; Etapa 08 implementará descartes e vidas.

O resultado abstrato de execução de instrução/bloco pode ser normal, parar(destino), continuar(destino), retornar(função) ou falha. Destinos são resolvidos léxica e estaticamente; não procurar laço de chamador dinamicamente. Um bloco apropriado consome sua transferência; demais resultados propagam. Em toda saída de escopo respeitar inicialização, propriedade e descarte único dos recursos envolvidos, a formalizar na Etapa 08.

`detalhar` continua diretiva de compilação; seu bloco de instruções obedece escopo e destinos de controle ordinários, sem criar laço ou função, não avalia opções com efeito em runtime. Fórmulas e precedências de políticas serão Etapa 07.

### S04.7. se, senão se e senão

A condição precisa ter tipo booleano, sem converter número, texto, coleção ou opcional em booleano. Avaliar o primeiro teste uma vez; se verdadeiro, executar seu bloco e terminar a cadeia. Se falso, avaliar próximo senão se, em ordem. O senão final, quando existir, é executado apenas se todos os testes forem falsos. Nenhum teste/ramo posterior é avaliado após uma escolha. Sem ramo escolhido e sem senão, seguir normalmente.

~~~tata
nota = 8

se nota >= 7:
    mostrar("Aprovado")
senão se nota >= 5:
    mostrar("Recuperação")
senão:
    mostrar("Reprovado")
~~~

Todos os testes e blocos devem ser semanticamente válidos independentemente da possibilidade de execução. Cada bloco tem seu próprio escopo. Atribuições a vínculos externos visíveis são permitidas. Senão liga-se a se conforme gramática e indentação existentes, não a enquanto/para.

### S04.8. enquanto

Avalia condição booleana **antes** de cada iteração. Falso encerra imediatamente (inclusive zero iterações); verdadeiro executa o bloco. Término normal ou continuar volta ao teste. Parar encerra sem reavaliar condição. Falha ou retorno não são convertidos em resultado normal.

~~~tata
contador = 1
enquanto contador <= 10:
    mostrar(contador)
    contador += 1
~~~

O teste não é armazenado como um valor fixo entre iterações; pode depender de estado atualizado. Laço infinito intencional é permitido; não inserir cota de iteração silenciosa na linguagem.

### S04.9. repetir

#### S04.9.1 Quantidade fixa

~~~tata
repetir 5 vezes:
    mostrar("Tatá")
~~~

Avaliar expressão de contagem uma vez antes de iniciar laço; exige inteiro/natural de qualquer largura. Contagem negativa causa F0405 quando a operação é avaliada; zero executa zero vezes. Converter a contagem matemática válida em número de iterações natural64 (todo inteiro não negativo do catálogo cabe). Manter contador interno de restantes; não expondo um vínculo oculto ao autor. Depois de iteração terminada ou continuar, consumir uma unidade; parar termina diretamente. Não recalcular contagem se a variável da expressão for alterada dentro do corpo. Evitar overflow mesmo se a contagem inicial for o máximo natural64; não usar incremento que precise passar do máximo. Limites do oráculo de testes não são limites da Tatá.

~~~tata
quantidade = 3
repetir quantidade vezes:
    quantidade = 0
    mostrar("Executa três vezes")
~~~

Esse código ainda executa três iterações, pois a contagem foi capturada antes.

#### S04.9.2 Pós-teste

~~~tata
resposta = ""
repetir:
    entrada = ler_opcional("Continuar? ")
    se não tem_valor(entrada):
        parar
    resposta = obter_valor(entrada)
até resposta == "não"
~~~

Iniciar o corpo pelo menos uma vez, salvo falha anterior à operação. Em término normal do corpo ou continuar, sair do escopo do corpo e avaliar a condição booleana de até uma vez: verdadeiro encerra, falso inicia próxima iteração. Parar encerra sem avaliar até. Retorno/falha propaga.

A condição pertence ao **escopo envolvente**, não ao escopo temporário do corpo. Declarar fora os dados usados em até. Isso evita ler nome local que uma execução com continuar poderia não inicializar. A gramática existente exige até alinhado a repetir, sem dois-pontos no final.

### S04.10. para e intervalo

#### S04.10.1 Intervalos semiabertos

Adicionar a abstração predefinida `intervalo[T]`, que a Etapa 02 deixou como candidata. É descritor imutável, por valor, de uma sequência de inteiros: limites do tipo T e passo matemático não zero. T deve ser um tipo inteiro ou natural concreto. Não precisa alocar lista dos elementos. Tamanho físico final do descritor fica para Etapa 08; nenhuma ABI pública é congelada.

| Forma | Sequência conceitual |
|---|---|
| intervalo(fim) | começa em zero, passo +1 |
| intervalo(início, fim) | começa em início, passo +1 |
| intervalo(início, fim, passo) | passo explicitamente positivo ou negativo |

A sequência contém o início se ele está na direção válida, **exclui fim**. Passo positivo usa condição atual < fim; negativo usa atual > fim. Limites iguais ou direção incompatível produzem vazio, sem trocar limites. Passo zero é F0406 inclusive se início=fim. Nenhuma alteração de gramática e nem da semântica dos números.

~~~tata
para numero em intervalo(1, 11):
    mostrar(numero)

para numero em intervalo(1, 6, 2):
    mostrar(numero)

para numero em intervalo(5, 0, -2):
    mostrar(numero)
~~~

Sequências, respectivamente: 1 a 10; 1,3,5; 5,3,1.

**Resolução de tipo:** T vem exclusivamente dos limites, não do passo nem do destino externo da chamada. Um limite usa seu tipo; dois limites usam mesma contextualização de literal numérico e união inteira exata da Etapa 03. Não escolher união decimal nem fazer coerção de assinado a natural sem prova exigida pelas regras. Limites cujo domínio não permite união exigem escolha explícita. A forma `intervalo::[T](...)` fixa T e fornece contexto aos limites; ainda é preciso satisfazer conversões exatas. Início e passo implícitos são 0 e +1. Passo escrito é avaliado/autotipado como inteiro/natural independentemente de T, e seu sinal/magnitude são respeitados. Assim admite-se passo negativo com limites naturais, sem converter o passo a natural. Uma chamada exige um, dois ou três argumentos. Avaliar limites e passo, se fornecido, uma vez na ordem escrita.

~~~tata
r = intervalo::[natural8](1, 11, 2)
mostrar(tamanho(r))

para numero em r:
    mostrar(numero)
~~~

Intervalo é armazenável, reutilizável, tem identidade de tipo por parâmetro T invariante. Igualdade de dois intervalos do mesmo tipo compara descritores (início, fim, passo), não verifica se duas sequências diferentes produzem os mesmos elementos; sem ordem relacional. Pode aparecer em compostos armazenáveis, possui formato de exibição (seção 2), mas não é admitido como tipo de constante neste recorte, não amplia a lista DEC-40 e não admite indexação ou mutação de seus limites. Tamanho(intervalo) retorna natural64, sem materialização. Uma anotação externa não altera retroativamente T da chamada; usar forma ::[T] ou limites adequadamente tipados.

**Avanço seguro:** manter atual comparado matematicamente com fim. Após produzir atual, calcular distância positiva até fim; se magnitude do passo ≥ distância, encerrar. Somar/subtrair a magnitude somente quando próximo fica estritamente antes de fim, na direção válida e dentro da faixa de T. Não calcular valor posterior inútil que extrapole a largura (por exemplo natural64 máximo). Magnitude de passo assinado mínimo deve ser obtida sem negá-lo no próprio tipo limitado. Com limites de mesmo T, distância máxima é 2^64-1; usar aritmética suficiente ou diferença sem sinal provada correta. Contagem é zero na direção inválida, senão 1 + quociente inteiro de (distância-1) por magnitude. Esta fórmula evita overflow de distância+magnitude-1 e não exige enumerar os elementos.

#### S04.10.2 Elementos e iteração

| Tipo iterável | Elemento recebido |
|---|---|
| intervalo[T] | T |
| lista[T] | T, em ordem da lista |
| texto | caractere por escalar Unicode, em ordem |
| dicionário[K,V] | tupla[K,V] por entrada, em ordem de inserção |
| tupla[T,...,T] | T, quando todas as posições têm o mesmo tipo canônico |

Tupla heterogênea não é iterável no núcleo; usar índices constantes ou converter a coleção intencionalmente. Opcional, número isolado, registro e classe não são iteráveis automaticamente. Não criar protocolo de iteradores de usuário nesta etapa; poderá ser especificado após genéricos/interfaces.

A expressão de iteração é avaliada **uma vez**, no escopo envolvente antes de introduzir nome de iteração. Capturar seu valor lógico e percorrer na ordem especificada. Para valores por valor copiáveis, conteúdo/ordem/quantidade do snapshot não mudam quando o vínculo de origem é atualizado. Não obrigar duplicação física: empréstimo comprovadamente estável, cópia sob escrita, transferência não observável ou outro mecanismo seguro podem satisfazer o contrato (Etapa 08). Identidade de eventual objeto dentro de elemento não é clone profundo; regras futuras de referências controladas aplicam-se. Para recursos não copiáveis, exigências de extração/movimento deverão ser verificadas; não permitir duplicação insegura.

Cada iteração declara novo vínculo local mutável do tipo de elemento. O cabeçalho para é declaração explícita de iteração; pode sombrear vínculo externo não protegido, sem alterá-lo. Alterar variável local não modifica coleção por referência nem altera o próximo elemento. Não usar binding após laço, a menos que já exista um externo. Em término normal ou continuar, descartar escopo e avançar próximo elemento uma vez. Parar descarta escopo e finaliza sem avançar/ler próximo. Falha/retorno propaga. Garantir liberação/vida do iterador e snapshot em todas essas saídas.

Texto deve ser percorrido linearmente por escalares UTF-8, sem indexar repetidamente desde o início a cada iteração. Dicionário fornece par de chave-valor, não apenas chave; acessar par[0] e par[1]. Não prometer mutabilidade por referência do par.

~~~tata
nomes = ["Ana", "João", "Maria"]
para nome em nomes:
    mostrar(nome)

agenda = {"Bia": 22, "Ana": 21}
para par em agenda:
    mostrar(par[0], par[1])

para letra em "Tatá":
    escrever(letra)
mostrar()
~~~

~~~tata
itens = [1, 2]
para item em itens:
    mostrar(item)
    itens.adicionar(9)
mostrar(itens)
~~~

Saída lógica prevista do segundo programa:

~~~text
1
2
[1, 2, 9, 9]
~~~

A iteração não percorre as novas entradas. Se lista for enorme, não se deve inferir que sempre haverá cópia física integral; custo real será avaliado em memória/desempenho/inspeção.

### S04.11. escolher, caso e padrão

Escolher avalia a expressão selecionadora exatamente uma vez. Para o núcleo, seu tipo T deve ser armazenável, elegível a constante segundo DEC-40 e comparável por igualdade da Etapa 03: escalares, texto e compostos opcionais/tuplas/registros que cumpram esses contratos. Não usar listas/mapas mutáveis, intervalos ou classes por identidade como seletores de constante desta revisão.

Rótulos de caso são expressões constantes, avaliadas na compilação no tipo esperado T, com materialização de literais e conversões implícitas seguras; sem efeitos de usuário e sem variável mutável. Todos são verificados mesmo se seu ramo é inatingível. Falha em avaliação obrigatória é erro de compilação. Proibir valores duplicados após materialização/conversão e igualdade, inclusive no mesmo caso: 1 e 0x1 duplicam em inteiro; +0.0 e -0.0 duplicam em decimal; textos com sequências diferentes permanecem distintos. Cada caso admite lista de rótulos conforme gramática. Padrão facultativo único e final.

~~~tata
opção = 2

escolher opção:
    caso 1:
        mostrar("Cadastrar")
    caso 2, 3:
        mostrar("Consultar ou editar")
    padrão:
        mostrar("Opção inválida")
~~~

Comparar seletor com valores constantes sob igualdade de T; uma correspondência executa seu bloco e sai naturalmente de escolher, **sem cair no caso seguinte**. Na ausência de correspondência, executar padrão se existir; caso contrário, não fazer nada. Não exigir exhaustividade nem parar final. Decisões de código de máquina (switch/hash/verificação/árvore) devem ser semanticamente equivalentes, sobretudo para textos/compostos; não tratar hash sozinho como igualdade.

~~~tata
apelido: opcional[texto] = ausente
escolher apelido:
    caso ausente:
        mostrar("Sem apelido")
    caso presente("Ana"):
        mostrar("Ana")
    padrão:
        passar
~~~

Suporta correspondência de valores completos, não casamento de padrões, destructuring, guardas em caso nem desvinculação automática do payload. Para comparar dados não elegíveis a constante ou testes dinâmicos, usar se.

### S04.12. Transferências parar, continuar, passar, retornar

| Comando | Alvo léxico / consequência |
|---|---|
| parar | Encerra o laço (enquanto/para/repetir) ou escolher mais próximo, e segue após esse construto |
| continuar | Próxima iteração do laço mais próximo; escolher não é alvo de continuar |
| passar | Nenhum efeito; ocupa bloco intencionalmente sem ação |
| retornar | Saída da função corrente (regras de resultado/assinatura na Etapa 05); rejeitado no arquivo de entrada fora de função |

Não aceitar parar fora de construto interrompível nem continuar fora de laço, mesmo dentro de ramo não selecionado. Não há rótulos ou níveis explícitos de interrupção nesta gramática. Parar em escolher dentro de laço encerra apenas escolher se for o construto mais próximo; continuar pode sair de escolher rumo ao laço envolvente. Parar não encerra todo o processo por padrão. Destinos não atravessam limite de função, método ou construtor; validade de retorno em rotinas específicas será Etapa 05/06.

| Laço | Destino de continuar |
|---|---|
| enquanto | Reavaliar condição prévia |
| para | Avançar para próximo elemento do mesmo snapshot/intervalo |
| repetir N vezes | Consumir iteração e verificar restantes |
| repetir até | Avaliar a condição posterior no escopo envolvente |

~~~tata
para numero em intervalo(1, 11):
    se numero == 3:
        continuar
    se numero == 6:
        parar
    mostrar(numero)
~~~

Resultado lógico: linhas 1,2,4,5.

~~~tata
para numero em intervalo(4):
    escolher numero:
        caso 1:
            continuar
        caso 2:
            mostrar("dois")
            parar
        padrão:
            passar
    mostrar("Laço:", numero)
~~~

Saída:

~~~text
Laço: 0
dois
Laço: 2
Laço: 3
~~~

O caso 1 salta o restante do corpo; parar no caso 2 sai apenas de escolher. Passar garante bloco sintaticamente válido, mas não altera estado. Retorno ou falha que venha de uma instrução não é tratado como parar/continuar implícito.

### S04.13. Exemplo integrador — somar inteiros até zero

Caso de referência de aprendizado e de uso seguro de fluxo: entradas malformadas são rejeitadas sem terminar a soma; zero é sentinela; EOF também encerra; não ler depois da sentinela. Soma mantém tipo inteiro64 (sujeito às checagens da Etapa 03).

~~~tata
soma: inteiro64 = 0

enquanto verdadeiro:
    linha = ler_opcional("Digite um inteiro (0 para sair): ")
    se não tem_valor(linha):
        parar

    candidato = tentar_converter::[inteiro](obter_valor(linha))
    se não tem_valor(candidato):
        mostrar("Entrada inválida")
        continuar

    numero = obter_valor(candidato)
    se numero == 0:
        parar

    soma += inteiro64(numero)

mostrar("Soma geral:", soma)
~~~

Para fluxo de entrada com 10, abc, 20, 0, cada um em uma linha, resultado lógico de soma 30. Para entrada 5,7 e EOF, inclusive 7 sem terminador, soma 12. O programa fonte tem sintaxe validada; verificaram-se também os cenários estruturados correspondentes no oráculo, não houve execução de fonte pela Tatá.

### S04.14. Projeção para Tatá IR e validação contextual

A análise semântica determina tipos, escopos, alvos de transferência, guardas e constantes antes de baixar para Tatá IR tipada única (DEC-06, DEC-09, DEC-50). Os blocos internos e arestas de fluxo seguem os contratos:

| Construção | Blocos/arestas conceituais |
|---|---|
| se/senão se/senão | teste → ramo verdadeiro/seguinte; ramos normais → junção |
| enquanto | teste prévio → corpo ou saída; corpo normal/continuar → teste; parar → saída |
| repetir N | obter contagem → teste restantes → corpo → reduzir → teste |
| repetir até | corpo inicial → teste posterior; verdadeiro → saída, falso → corpo |
| para | obter valor/snapshot → próximo elemento válido → novo vínculo/corpo → avanço; exaustão → saída |
| escolher | temporário de seletor → despachos por constantes → ramo → junção |
| e/ou | teste de operando esquerdo → bloco direito somente quando necessário → resultado booleano |
| atribuição | resolver lugar → estabilizar → avaliar/calc/validar → efetivar → fim da reserva |

Na IR, explicitar alvos de parar/continuar como arestas próprias, não saltos arbitrários que cruzam inicialização/vida. Cada caminho de saída (normal ou abrupto) termina escopo e reserva pertinente; a especificação de propriedade e falhas na Etapa 08 completará limpeza. Não inserir novas avaliações de condições, argumentos, índices ou conversões por duplicação de blocos. Desugar a mesma forma semântica independentemente de política automática ou detalhe explícito.

Comandos de I/O, ordenação de argumentos/efeitos, verificação de limites de intervalo e curto-circuito são observáveis. Otimizações válidas devem manter a saída e as falhas definidas sob mesmas entradas. Nenhuma promessa de desempenho nativo foi comprovada por esta etapa.

### S04.15. Diagnósticos, falhas e critérios de boa formação

Manter famílias E (erros de compilação) e F (falhas de avaliação) da Etapa 03. Os identificadores novos propostos são:

| Código | Condição | Orientação |
|---|---|---|
| TATA-E0401 | Condição ou operador lógico com tipo não booleano | Usar comparação, expressão booleana ou tem_valor |
| TATA-E0402 | Aridade de console não admitida ou tipo não formatável | Verificar assinatura; não fornecer vazio como valor |
| TATA-E0403 | Contagem de repetir não inteira ou valor não iterável por tipo | Usar inteiro/natural, intervalo ou coleção adequada |
| TATA-E0404 | Tipo/quantidade de argumentos de intervalo inválidos | Limites/passos inteiros e larguras válidas |
| TATA-E0405 | Seletor/rótulo inválido, rótulo não constante, duplicação ou avaliação constante falha | Usar valores constantes compatíveis e distintos |
| TATA-E0406 | parar sem laço ou escolher envolvente válido | Mover para construto apropriado |
| TATA-E0407 | continuar sem laço envolvente válido | Usar dentro de laço |
| TATA-E0408 | retornar fora de função | Não usar no topo do arquivo de entrada |
| TATA-F0401 | EOF em ler exigida, sem linha pendente | Considerar ler_opcional |
| TATA-F0402 | Erro de transporte de entrada | Informar falha, não produzir linha fictícia |
| TATA-F0403 | Codificação da linha inválida/truncada | Informar linha inválida, não substituir silenciosamente |
| TATA-F0404 | Erro de escrita ou flush | Não fingir sucesso; prefixo pode existir |
| TATA-F0405 | Contagem de repetir negativa quando avaliada | Usar contagem não negativa |
| TATA-F0406 | Passo zero de intervalo quando avaliado | Selecionar passo diferente de zero |
| TATA-F0407 | Mutação conflitante de lugar reservado | Separar operações que possam invalidar destino |

Erros de tipo/compatibilidade/faixa anteriores ainda podem ser emitidos (por exemplo E0303 para prompt não textual ou E0304 para literal que não cabe no tipo de limite/rótulo). A avaliação de condição ou dado inválido deve respeitar alcance e curto-circuito, e falhas previsíveis devem ser refletidas em mensagens pedagógicas (DEC-49). Nenhuma decisão desta etapa fecha capturabilidade, código de saída em falha, RAII, propagação de erro ou recuperação: Etapa 08.

Exemplo de diagnóstico futuro (não saída de compilador existente):

~~~text
erro [TATA-E0407]: continuar não possui laço envolvente
  arquivo: exemplo.tata, linha 4
  motivo: escolher é seleção, não laço
  sugestão: use parar para terminar escolher, ou coloque continuar em um laço
~~~


---

## S05 — Funções, genéricos e módulos

**Origem:** Tata_Etapa_05_Funcoes_Modularizacao_v0.5.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S05.1. Recursos, sintaxe e recorte

| Forma | Regra de 1.0 |
|---|---|
| função nome(parâmetro: Tipo, ...) | Declaração nomeada no topo, zero ou mais parâmetros posicionais tipados |
| -> Tipo | Resultado armazenável; ausência da anotação equivale a -> vazio |
| retornar expressão | Retorno de valor compatível com resultado declarado |
| retornar | Retorno sem valor, somente em rotina de resultado vazio |
| nome(argumentos) | Chamada estática, inferência dos argumentos de tipo se necessário |
| nome::[T, ...](argumentos) | Especialização explícita de todos os argumentos genéricos |
| função nome[T, U](...) | Parâmetros de tipo com identidade léxica e especialização estática |
| função nome[T: Interface](...) | Limite nominal; relação de implementação definida na Etapa 06 |
| módulo caminho / importar caminho como apelido | Identidades e importações resolvidas pelo compilador |

~~~tata
função somar(a: inteiro, b: inteiro) -> inteiro:
    retornar a + b

resultado = somar(10, 20)
mostrar(resultado)
~~~

Parâmetros têm tipo declarado; retorno de valor também. Não inferir assinaturas públicas ou privadas a partir de seus corpos. Isso evita que o tipo de uma chamada dependa de ordem de análise, recursão ou do contexto do chamador. Variáveis locais continuam inferidas; argumentos genéricos podem ser inferidos (seção 8). Nomes de função não são valores de tipo função na 1.0. Não há funções aninhadas, closures, parâmetros por referência mutável, argumentos nomeados, variádicos de usuário, parâmetros opcionais/padrão de função, operadores sobrecarregáveis por usuário, despacho dinâmico de funções livres ou execução de função de usuário em tempo de compilação. Padrões de campos de registros (DEC-47) são uma regra de construção distinta.

Chamada com zero argumentos é válida; lista de parâmetros/chamada conserva vírgula final permitida por EBNF. Não existe declaração de protótipo sem corpo para função livre. Pode-se usar passar no corpo de função vazia.

~~~tata
função cumprimentar(nome: texto):
    mostrar("Olá,", nome)

função nada() -> vazio:
    passar

cumprimentar("Ronalde")
nada()
~~~

### S05.2. Unidades, entrada e ambientes de nomes

#### S05.2.1 Declarações de topo

Uma compilação possui uma unidade de entrada determinada pelo driver e zero ou mais módulos importados. A unidade de entrada tem **dois ambientes distintos**: ambiente de declarações de seu módulo e corpo sintético da entrada. Todos os arquivos têm identidade lógica de módulo (seção 10). Prefixo de cabeçalho opcional e importações segue DEC-24. O parser emprega arquivo_entrada para a unidade selecionada e arquivo_modulo para as outras.

- Funções, tipos nominais e constantes declarados no topo são símbolos do módulo; coletá-los antes de verificar assinaturas, constantes ou corpos. Constantes de topo pertencem ao módulo mesmo quando aparecem entre instruções da entrada.
- Instruções de topo da entrada formam, em sua ordem textual, o corpo sintético da entrada. Uma variável criada por elas **não é uma global**. Uma rotina de topo não captura nem consulta as variáveis desse corpo.
- Um módulo importado só contém declarações, nunca instruções de topo ou variáveis mutáveis de módulo. Importar não chama inicializadores arbitrários, não inicia I/O e não carrega objetos de forma implícita.
- Declarações do mesmo módulo e seus imports estão disponíveis em todas as assinaturas e funções dessa unidade, independentemente de sua posição textual. Constantes e padrões de campos são avaliados por dependências, não por ordem de execução.
- A entrada normal termina com código 0 (DEC-61). A função sintética é infraestrutura interna; não criar símbolo main obrigatório ou tornar retornar válido no topo. A unidade de entrada não pode ser importada, nem pela própria unidade ou por outro nome físico.

~~~tata
mostrar(dobro(5))

função dobro(valor: inteiro) -> inteiro:
    retornar valor * 2
~~~

O exemplo pode chamar a função antes de sua declaração textual: a assinatura é conhecida antes da execução. Isto não antecipa inicialização de locais.

~~~tata
constante LIMITE = 10

função limite() -> inteiro:
    retornar LIMITE

mostrar(limite())
~~~

#### S05.2.2 Escopo léxico e identidade

Uma declaração resolve para identidade de símbolo, não apenas sua grafia ou o nome físico do arquivo. Para cada nome não qualificado, consultar nesta ordem, depois das restrições de proteção:

1. Frames locais léxicos, do bloco atual ao frame raiz da função ou entrada.
2. Parâmetros de tipo daquela declaração, se houver (somente denotam tipos).
3. Ambiente do módulo de definição, contendo seus símbolos de topo e seus aliases de importação.
4. Ambiente predefinido inicial.

Nunca consultar a pilha dinâmica do chamador. A assinatura resolve seus tipos no ambiente de módulo acrescido dos parâmetros de tipo, antes de introduzir os parâmetros de valor. Declarações locais aparecem após seu inicializador ser verificado no ambiente anterior. Parâmetros de valor entram inicializados no mesmo frame raiz do corpo; uma declaração explícita repetindo parâmetro nesse mesmo frame é erro.

Identidade de função: declaração resolvida pertencente a um grupo de sobrecargas; identidade de tipo nominal: declaração resolvida em seu módulo, mais argumentos canônicos de tipo. Alias de módulo ou de tipo predefinido não cria identidade nova. Uma grafia possui uma única categoria por escopo: variável, constante, grupo de funções, tipo ou alias de módulo; não pode haver tipo e função livre distintos de mesmo nome no mesmo ambiente. A chamada a um tipo de registro é construção daquele tipo, e não sobrecarga de função com o mesmo nome. As categorias predefinidas combinadas de tipo-conversão e tipo-intervalo são exceções intrínsecas conhecidas.

Se um nome foi resolvido mas sua categoria não serve à operação (por exemplo variável chamada como função, tipo usado como valor, módulo sem seleção de símbolo), emitir erro, sem procurar por outro nome mais externo. Um alias seguido de ponto seleciona membro público do módulo; uma variável seguida de ponto usa as regras de membro do valor, nunca busca módulo sombreado.

#### S05.2.3 Introdução e sombreamento

| Forma | Regra |
|---|---|
| x = expressão, sem vínculo visível | Declarar local inicializado, com tipo inferido |
| x = expressão, vínculo variável visível | Atualizar aquele vínculo, com seu tipo fixo |
| x = expressão, constante visível | Erro de mutabilidade |
| x = expressão, função/tipo/alias visível | Erro de categoria; não criar sombra acidental |
| variável x = ... / x: T = ... / variável x: T = ... | Declarar novo vínculo no frame atual, com sombra intencional se nome permitido |
| constante x = ... (dentro de bloco) | Declaração local imutável, expressão pura de compilação |
| parâmetro de função ou vínculo de para | Novo vínculo explícito no frame pertinente, podendo sombrear nome externo permitido |
| x += ... etc. | Exige variável/lugar existente, tipo e estabilidade conforme DEC-60 |

Não repetir um nome no mesmo frame; sombra léxica explícita em frame interno é permitida inclusive sobre símbolos de módulo não protegidos. Recomendar aviso educativo ao sombrear função, tipo, alias ou parâmetro. Nome local sombreado continua inacessível por procura externa implícita; não há operador de qualificação do próprio módulo adicional. Escolher outro nome é a solução. Parâmetros de tipo não admitem redefinição durante a declaração/especialização do corpo; são tipos e não variáveis. Nenhum vínculo de qualquer categoria pode redefinir nomes protegidos (seção 3) de modo não qualificado.

~~~tata
função exemplo(numero: inteiro) -> inteiro:
    se verdadeiro:
        variável numero = 100
        mostrar(numero)
    retornar numero

mostrar(exemplo(10))
~~~

Saída lógica 100 seguida de 10. Após o bloco, volta a ser visível o parâmetro original. Cada chamada, inclusive recursiva, recebe novos vínculos. Cada ramo/iteração encerra escopo como na DEC-61. Nome declarado numa alternativa não existe numa alternativa irmã ou no ponto seguinte. Sem acesso a dados não inicializados. Por ser uma linguagem estaticamente tipada, toda grafia de nome/declaração é verificada também em ramos inalcançáveis.

### S05.3. Ambiente predefinido e resolução da chamada

Os seguintes nomes globais do núcleo, e somente as novas extensões futuras expressamente versionadas desse núcleo, têm proteção semântica em todos os escopos não qualificados. Não são palavras reservadas léxicas; o lexer da Etapa 02 permanece idêntico.

| Categoria | Nomes |
|---|---|
| Escalares e aliases | inteiro8, inteiro16, inteiro32, inteiro64, inteiro; natural8, natural16, natural32, natural64, natural; decimal32, decimal64, decimal; booleano, caractere, texto, vazio |
| Falhas | falha (tipo selado, C04) |
| Construtores de tipos | lista, dicionário, tupla, opcional, intervalo |
| Console | mostrar, escrever, ler, ler_opcional |
| Conteúdo/medidas | tamanho, tamanho_bytes |
| Opcionais | presente, tem_valor, obter_valor, valor_ou |
| Conversões especiais | aproximar, truncar, tentar_converter |

Chamadas de conversão Tipo(valor) para escalares, intervalo(...), e as outras intrínsecas conservam seus contratos das Etapas 03–04. Não simular mostrar com função de usuário variádica. Essas operações têm assinaturas ou famílias de assinaturas de núcleo; não entram em grupos de sobrecarga de usuário, não são redefiníveis por estes e não exigem importar biblioteca para o programa mínimo. Contexto intrínseco de presente e de literais compostos continua conforme DEC-37/DEC-43/DEC-45; intervalo não usa tipo de destino para ampliar seus limites. Nomes de membros de tipos (por exemplo adicionar, remover_em, obter, remover) não são predefinidos globais; são resolvidos pelo receptor. Membros futuros serão Etapa 06.

Resolver chamada por categoria da expressão chamável: grupo de funções livres; tipo construível ou escalar de conversão; intrínseca; membro de tipo com contrato próprio. Não há tentativa de interpretar dados comuns como endereço de código. Não despachar chamada por string/nome dinâmico. Chamadas genéricas explícitas só existem para famílias que admitem argumentos de tipo no contrato; por exemplo inteiro::[texto](...) não vira uma conversão genérica e mostrar::[inteiro](...) é inválida.

### S05.4. Parâmetros, sequência de avaliação e transferência

O contrato de passagem é por valor para tipos de valor (DEC-46, DEC-47). Os parâmetros são locais mutáveis com tipo fixo. Texto é imutável; coleções e registros copiáveis mantêm independência lógica. Um argumento não é uma referência implícita de escrita para a variável do chamador. Não usar posição de argumento como lugar de alias. Futuras referências controladas de classes preservam a identidade do objeto conforme Etapa 06, não clonam implicitamente seu objeto. Recursos exclusivos não copiáveis exigirão movimento válido/prova ou rejeição, e não cópia/liberação indevida; políticas e inspeção em 07–08.

~~~tata
função alterar(numero: inteiro):
    numero = 100
    mostrar(numero)

valor = 10
alterar(valor)
mostrar(valor)
~~~

~~~tata
função acrescentar(itens: lista[inteiro]) -> lista[inteiro]:
    itens.adicionar(3)
    retornar itens

originais = [1, 2]
novos = acrescentar(originais)
mostrar(originais)
mostrar(novos)
~~~

Saída lógica [1, 2] e [1, 2, 3]. O comportamento não exige cópia profunda física de armazenamento a cada chamada; a implementação poderá mover/compartilhar/COW/escapar de alocação mediante equivalência e prova de validade.

Etapas da chamada conhecida (DEC-58, DEC-60):

1. Resolver a declaração e todos os tipos/planos de conversão estaticamente; verificar todos os argumentos antes da geração de código.
2. Avaliar os argumentos da esquerda para direita, cada um uma vez. Para cada argumento, realizar materialização/contexto e conversão segura correspondente antes de prosseguir ao seguinte. Nada da sondagem de sobrecarga executa I/O ou código de usuário.
3. Se houver falha, não avaliar argumentos posteriores nem entrar na rotina; liberar temporários válidos, conservar efeitos anteriores. Não efetivar atribuição de destino pendente (ela mantém a reserva lógica da Etapa 04).
4. Inicializar um novo frame de parâmetros com os valores adaptados e executar o corpo. Não ler ou compartilhar vínculo mutável externo implicitamente.
5. Ao retornar valor, avaliar a expressão e adaptá-la ao tipo declarado enquanto seu escopo ainda existe; transferir resultado válido antes do descarte de locais. Retorno de valor copia/move segundo semântica do tipo/propriedade, nunca devolve lugar local inválido.
6. Ao sair, encerrar frames e reservas das expressões conforme DEC-69. Falha propaga pelo mecanismo da Etapa 08; esta etapa não fixa captura, desenrolamento, ABI de falhas ou estratégia de pilha.

Chamadas de resultado armazenável podem ser instruções e descartar resultado (sugerir aviso quando provavelmente acidental); o descarte deve respeitar propriedade. Chamada de resultado vazio é instrução; não pode ser argumento, inicializador, operando, elemento de coleção, ou expressão de resultado de uma outra rotina. Vazio não é um valor. Chamadas recursivas normais e mútuas são permitidas, com assinaturas conhecidas e mesmos contratos de retorno; exaustão de pilha/recursos precisa falha definida na implementação futura.

### S05.5. Retorno e cobertura de caminhos

#### S05.5.1 Tipo de resultado

Se não houver anotação, o resultado é vazio. Escrever -> vazio produz exatamente a mesma assinatura e semântica. Em função de resultado vazio, retornar sem expressão ou alcançar fim normal é permitido. Retornar expressão (mesmo chamada de resultado vazio) é erro. Em função de resultado T armazenável, todo retornar alcançável ou inalcançável precisa de expressão compatível; não permitir retornar sem valor. O literal direto recebe contexto de T e as operações internas conservam DEC-38. A função só pode concluir normalmente entregando T; nunca fabricar zero, ausência, texto vazio ou valor default por falta de retorno. Resultado do chamador não determina a assinatura.

~~~tata
função faixa(nota: inteiro) -> texto:
    se nota >= 7:
        retornar "Aprovado"
    senão:
        retornar "Em revisão"

mostrar(faixa(8))
~~~

~~~tata
função sair_se(condicao: booleano):
    se condicao:
        retornar
    mostrar("Continuou")

sair_se(verdadeiro)
~~~

Exemplo de recursão com saída normal e verificações preservadas; valores grandes não recebem promessa de ausência de overflow:

~~~tata
função fatorial(n: natural32) -> natural64:
    se n == 0:
        retornar 1
    retornar natural64(n) * fatorial(n - 1)

mostrar(fatorial(5))
~~~

#### S05.5.2 Regra de análise de saída

Separar verificação de boa formação de toda árvore (inclusive código inalcançável) da prova estrutural de que não existe caminho normal até o fim sem valor. Usar conjuntos abstratos de saídas N (normal), R (retorno), P (parar), C (continuar). P/C têm destinos léxicos; na tabela abaixo abrevia-se o destino mais próximo que pode ser consumido pelo construto. Funções são barreiras léxicas: nenhum P/C ou R escapa para uma função chamadora como salto de controle.

| Construção | Conjunto de saídas conservador |
|---|---|
| Instrução comum (inclusive chamada) | N; não presumir que chamada sempre falha ou nunca retorna |
| retornar / parar / continuar | R / P / C com destino resolvido |
| Sequência A; B | A sem N, acrescentar saídas B se A tem N |
| se/senão se/senão | União dos ramos potencialmente selecionáveis; N se ainda há caminho sem ramo |
| escolher | União dos casos e padrão; N adicional se sem padrão; P destinado à escolha torna-se N |
| enquanto condição | Se literal falso: N. Caso contrário propagar R do corpo; N se teste pode ser falso ou existe P destinado ao laço; consumir C/P |
| para / repetir N vezes | N mais possíveis R do corpo; admitir zero iterações para a prova, consumir C/P |
| repetir corpo até condição | Corpo ao menos uma vez; propagar R; N se P do laço, ou N/C do corpo e teste pode ser verdadeiro; consumir C/P |
| detalhar | Saídas do bloco, sem novo destino P/C/R |

Para se e enquanto/até, somente literal booleano direto (incluindo agrupamento) pode decidir se ramo/teste é necessariamente verdadeiro/falso na prova mínima. Não usar resultado de variáveis, chamadas ou otimizações para eliminar caminhos na aceitação. Para escolher, exigir padrão ou retorno após escolha para prova de cobertura, mesmo se os rótulos booleanos parecem exaustivos. A regra deliberadamente conservadora pode requerer retorno explícito em código matematicamente total. O compilador deve produzir a mesma decisão de aceitação em todos os perfis. Não aceitar retornos de tipo incorreto em código pulado; uma falha F só é observável quando avaliada, salvo avaliação constante obrigatória.

Função não vazia é bem formada quanto à cobertura se N não está entre suas saídas de raiz. Divergência estruturalmente comprovada (por exemplo enquanto verdadeiro sem caminho de parar) não constitui retorno de valor, nem caminho normal sem valor. Essa permissão é semântica, não promessa de que qualquer laço termine; não usar falha de memória/overflow como prova. A regra é aplicada a cada especialização concreta. Em função de resultado vazio, o N final é normalizado para retorno sem valor. Retorno no corpo sintético da entrada continua E0408.

### S05.6. Assinaturas e grupos de sobrecarga

Para cada função livre, coletar nome, módulo de definição, lista ordenada de parâmetros (nomes e tipos), parâmetros genéricos e seus limites, tipo de resultado, corpo e visibilidade. A identidade de sobrecarga no mesmo módulo é:

~~~text
(nome, quantidade de parâmetros de tipo,
 lista ordenada de tipos dos parâmetros de valor em forma canônica)
~~~

Nos tipos, substituir os parâmetros de tipo por índices de sua posição na lista genérica (equivalência alfa). Resolver nominais por identidade, normalizar aliases inteiros/naturais/decimal e preservar estrutura/ordem de argumentos. Nome de parâmetro, nome de variável genérica, visibilidade, limites e tipo de resultado não diferenciam assinaturas com mesma chave. Não aceitar duas declarações com essa chave mesmo se resultados ou limites distintos. Aridade genérica diferente pode distinguir chaves (por exemplo fábrica[T]() e fábrica[T,U]()), mas todas as variáveis de tipo devem ser determinadas ou explicitadas para uma chamada. Funções de aridades de valor distintas são separadas normalmente. Uma assinatura não precisa ser unicamente aplicável para todos os argumentos possíveis; uma chamada ambígua é rejeitada.

Toda sobrecarga de um grupo tem visibilidade uniforme (privado por padrão ou todas públicas). Isto evita que um chamador externo obtenha resultado diferente por ocultação silenciosa de uma melhor sobrecarga privada. Para ter uma função auxiliar diferente privada, usar outro nome. Não sobrecarregar constantes, registros ou aliases como funções.

~~~tata
função somar(a: inteiro, b: inteiro) -> inteiro:
    retornar a + b

função somar(a: decimal, b: decimal) -> decimal:
    retornar a + b

mostrar(somar(10, 20))
mostrar(somar(1.5, 2.3))
~~~

### S05.7. Seleção estática de sobrecarga

O processo não executa nenhuma expressão para escolher a assinatura. Usar somente forma sintática, tipos, identidades e valor matemático de **literal** numérico simples para materialização (DEC-37), nunca valor atual de vínculo, parâmetro ou constante já tipada. Sobrecarga não permite estreitamento, empacotamento implícito de classe, conversão arbitrária de texto, conversão entre parametrizações invariantes, alteração de retorno ou escolha posterior em runtime. Subtipagem de classes/interfaces entrará como extensão justificada da Etapa 06 sem invalidar essa política.

#### S05.7.1 Candidatos aplicáveis

1. Resolver grupo e acesso no ambiente léxico (sem misturar grupos de importações); considerar somente aridade de valores exata.
2. Para ::[...], excluir não genéricos e exigir aridade genérica exata; sem lista explícita, tentar inferência da seção 8 para cada genérico. Verificar limites de tipos, armazenamento, restrições dos construtores e conformidade aplicável.
3. Obter parâmetros concretos e resultado pela substituição. Verificar cada argumento contra seu parâmetro, usando regras de DEC-37, DEC-38, DEC-41, DEC-43, DEC-45. Contexto esperado em um literal/materialização estrutural permitido não retroage para cálculo interno, chamada comum, valor já tipado ou escolha de sobrecarga da chamada que produz esse argumento. Um argumento que é chamada comum é resolvido independentemente do parâmetro externo; o retorno declarado fornece seu tipo. Intrínsecas deliberadamente contextuais continuam a ter seu contrato anterior.
4. Admitir somente candidatos compatíveis para todos os argumentos. Sondagens produzem planos descartáveis de análise estática, não executam funções ou materializam valores com efeito. Se um argumento tem erro de nome ou operação independentemente do contexto, não ocultá-lo por sondagem; se falha sem contexto apenas porque falta tipo ou literal não cabe no padrão, tentar contextualização lícita. Uma falha de runtime possível (ex.: divisor variável zero ou chave duplicada) não torna a assinatura inaplicável; somente tipo/forma restrita e materialização de literal na análise.
5. Se nenhuma assinatura aplicável, TATA-E0505 com motivos (incluindo E0506 para inferência/limite); não promover destino, avaliar valor, experimentar corpo ou fazer conversão explícita automaticamente.

Para uma expressão flexível (literal inteiro/decimal simples, lista/mapa/tupla literal, ausente, presente sem especialização explícita), tentar também tipo autônomo pelas regras já definidas. Pode não existir. Para expressão rígida, tipo resulta da própria análise; não depende de candidato. Booleano, caractere e texto literais têm tipos fixos. Contexto de opção, incluindo opção de opção, conserva exatamente a regra de uma injeção de DEC-43; ausente direto materializa etiqueta externa; presente expressa construção.

#### S05.7.2 Qualidade por argumento

Para um plano compatível com parâmetro P, determinar se houve **injeção opcional final implícita** a partir de outro tipo. Definir I=1 se houve, I=0 caso contrário; B é P quando I=0, ou payload imediato de P quando I=1. A construção direta do literal ausente de tipo P, ou chamada presente que já tem tipo P, não é injeção final. A qualidade é (I, G, B):

| G | Regra em relação ao tipo autônomo A e B |
|---|---|
| 0 | Identidade: A existe e é B |
| 1 | A existe e admite conversão base exata de domínio a B, sem injeção |
| 2 | Outra materialização contextual permitida, inclusive A inexistente |

I e G menores são melhores, primeiro I, depois G. Para duas qualidades com mesmos I/G e G=1, preferir o B estritamente mais específico entre os dois destinos pela conversão base implícita: B1 converte para B2 sem perda de domínio e B2 não converte para B1. Se forem canonicamente iguais, empate; se distintos, nenhum converte ao outro, são incomparáveis. Grades 0 ou 2 iguais empatam sem preferência arbitrária por largura/sinal ou tipo nominal. A sondagem verifica o plano efetivo contra P; A é usado para classificação, não para proibir contexto permitido de literal.

São consequências, para funções sobrecarregadas em um argumento:

| Argumento | Tipos de parâmetro candidatos | Seleção |
|---|---|---|
| literal 1 | inteiro, inteiro8 | inteiro (padrão autônomo exato) |
| literal 1 | inteiro8, inteiro16 | Ambígua, ambas materializações alternativas |
| literal 1 | inteiro8, inteiro64 | inteiro64 (conversão de todo domínio autônomo), não estreitar silenciosamente |
| vínculo inteiro8 | inteiro16, inteiro64 | inteiro16 (destino mais específico) |
| vínculo natural8 | natural16, inteiro16 | Ambígua (domínios incomparáveis) |
| vínculo inteiro32 | inteiro8, decimal64 | decimal64 (único aplicável) |
| vínculo inteiro64 | inteiro32, decimal64 | Nenhuma |
| literal 0.1 | decimal32, decimal64 | decimal64 |
| lista vazia | lista[inteiro], lista[texto] | Ambígua |
| ausente | opcional[inteiro], opcional[texto] | Ambígua |
| literal 5 | inteiro, opcional[inteiro] | inteiro (sem injeção) |
| vínculo lista[inteiro8] | lista[inteiro16] | Nenhuma, invariância |

Em particular, um literal alternativo cujo padrão não existe (por exemplo valor máximo natural64) pode ser aceito por um parâmetro explícito natural64. Não usar conversões do resultado para desempatar.

#### S05.7.3 Comparação entre candidatos

Cada candidato tem vetor ordenado de qualidades, uma por argumento. A domina B se, em cada argumento, A é melhor ou empata B, e em pelo menos um é estritamente melhor. Incomparabilidade não é empate. Sem diferença de qualidade em todos os argumentos e com lista de parâmetros concretos canonicamente idêntica, um candidato não genérico domina um genérico. Não há outros desempates: não somar pontuações das posições, não usar ordem textual/importação, contagem de tipos genéricos, tipo de retorno ou “especialização de padrão” ao estilo de outras linguagens.

Remover os candidatos dominados. Exatamente um não dominado vence; mais de um é E0507, com assinaturas e posições conflitantes, e sugestão de conversão/argumento de tipo explícito ou outro nome. Verificar e instanciar o corpo vencedor; se for semanticamente inválido, é erro, sem voltar para candidato inferior. Em f[T](T) e f[T](lista[T]) chamados com lista tipada, ambos podem ser exatos: se não houver outro fator de domínio, são ambíguos, não inferir uma regra oculta de prioridade. Isto evita regras implícitas mais difíceis para iniciantes.

~~~tata
função escolha(valor: inteiro8) -> texto:
    retornar "compacto"

função escolha(valor: inteiro16) -> texto:
    retornar "médio"

mostrar(escolha(inteiro8(1)))
~~~

Sem a conversão explícita no exemplo, escolha(1) é ambígua. Inteiro8(1) materializa o tipo explícito; assinatura escolhida é a compacta. Para parâmetros heterogêneos, f(inteiro, inteiro64) e f(inteiro64, inteiro) podem ser igualmente boas para f(1, 1): não escolher por primeiro argumento.

### S05.8. Genéricos: parâmetros, inferência e verificação

#### S05.8.1 Declarações e argumentos de tipo

~~~tata
função identidade[T](valor: T) -> T:
    retornar valor

mostrar(identidade(25))
mostrar(identidade("Tatá"))
mostrar(identidade(1.5))

numero = identidade::[inteiro64](25)
~~~

O nome T é um identificador de tipo léxico à declaração, não um tipo de runtime, uma palavra reservada ou uma variável cujo valor seja um objeto-tipo. Os argumentos são tipos concretos armazenáveis; não usar vazio, aridades inválidas ou tipos inexistentes. Nomes de parâmetros genéricos são distintos entre si e dos parâmetros de valor da mesma declaração; não redeclará-los no corpo. Não há inferência parcial explícita com buracos, valor inteiro como argumento genérico, argumento de tipo default ou parâmetro genérico de ordem superior.

As restrições de lista/mapa/opção/tupla/intervalo e identidade nominal da Etapa 03 e 04 não são suspensas pelo uso de T. Por exemplo dicionário[T,inteiro] só é bem formado numa instanciação se T for chave admissível; intervalo[T] só para T inteiro/natural. Um tipo não pode ser inferido do resultado desejado nem do tipo de uma variável de destino da chamada. A especialização explícita fornece contexto aos argumentos, não às operações internas deles.

#### S05.8.2 Inferência formal mínima (sem busca global)

Para cada candidato genérico, trabalhar com padrões dos parâmetros e argumentos de valor correspondentes. Não inspecionar corpo ou retorno para inferir. Aplicar as fases:

1. Analisar cada argumento autonomamente quando possível. Separar **evidência rígida** de tipo de expressão não flexível (incluindo variável, constante tipada, chamada ordinária, operador e texto/booleano/caractere fixos) e **evidência flexível** do tipo autônomo de literal numérico direto, lista/mapa/tupla literal, ausente ou presente contextual sem tipos explícitos. Se uma forma flexível não tem tipo autônomo completo válido, ela não fornece evidência inicial. Erros independentes de contexto continuam erros.
2. Para cada par padrão P e tipo autônomo A existente, colher evidências estruturais: se P é parâmetro de tipo T, acrescentar A ao conjunto de T; se P e A têm mesmo construtor/identidade nominal e aridade, percorrer argumentos em paralelo; em outra forma não extrair evidência por projeção arbitrária. Única adaptação de forma para inferência: na raiz inteira do par, P = opcional[Q] e A não opcional permitem colher de (Q,A), para a injeção de uma camada. Se A já for opcional, parear construtores normalmente, não tratar simultaneamente como payload adicional. Dentro de um tipo composto já materializado não injetar opção nem converter seus argumentos. Não inventar subtipagem de coleções.
3. Para cada T, se conjunto rígido não vazio, deve possuir exatamente um tipo canônico; ele determina T, ignorando evidência flexível para esse T. Se conjunto rígido vazio, conjunto flexível deve possuir exatamente um tipo canônico. Conjunto vazio ou com tipos diferentes é E0506 daquele candidato. Não unir tipos numéricos de argumentos repetidos nem escolher supertipo/variante “mais amplo” na inferência; usar tipo explícito, quando as conversões de argumentos forem permitidas. A inferência própria de uma lista literal continua usando o tipo comum de seus elementos (DEC-45); isso já fornece um tipo autônomo de lista.
4. Substituir os T inferidos, verificar tipos concretos e limites, e contextualizar todos os argumentos contra os parâmetros completos. Uma expressão flexível que não deu evidência pode agora ter tipo: []/ausente com tipo conhecido por outro argumento. Corrigir inferência não torna um argumento inadequado compatível. Para tipos explícitos ::[...], pular coleta e fornecer a substituição completa na ordem declarada.

Este procedimento é independente da ordem dos argumentos quanto à coleta de evidências de um mesmo T (sem alterar a associação posicional ou avaliação). Não inferir parcialmente componentes de expressão flexível cujo tipo autônomo inteiro seja indeterminado, não procurar tipos entre sobrecargas antes de resolver chamadas internas ordinárias, nem tentar combinações exponenciais de tipos. A limitação é intencional e recebe diagnóstico claro.

~~~tata
função primeiro_ou[T](itens: lista[T], padrão_valor: T) -> T:
    se tamanho(itens) == 0:
        retornar padrão_valor
    retornar itens[0]

mostrar(primeiro_ou([], 12))

pequeno: inteiro8 = 7
mostrar(primeiro_ou([], pequeno))
~~~

~~~tata
função primeiro[T](a: T, b: T) -> T:
    retornar a

compacto: inteiro8 = 7
outro: inteiro64 = 9
mostrar(primeiro(compacto, 3))
mostrar(primeiro::[inteiro64](compacto, outro))
~~~

Na primeira chamada de primeiro, o tipo rígido de compacto determina T=inteiro8, e 3 contextualiza-se nesse tipo. Sem lista explícita, primeiro(compacto,outro) não tem inferência única; o exemplo escolhe inteiro64 e usa só alargamento seguro. Um literal fora da faixa não se torna válido pelo fato de T conhecido. Ausente ou [] como única fonte de T, quando o argumento não determina tipo autônomo, exigem anotação/argumento explícito ou outra evidência. Tipos fixos do parâmetro sem T são verificados por compatibilidade, não dão evidência nova.

#### S05.8.3 Limites e verificação

A forma prevista [T: Interface] denota **um limite nominal de interface** por parâmetro. A anotação após dois-pontos deve resolver uma interface válida, não um escalar, registro, classe ou parâmetro de tipo isolado. Pode referir-se a parâmetros genéricos anteriores nos argumentos de um tipo de interface. Não aceitar autorreferência ou referência a parâmetro posterior em limite nessa versão, nem múltiplos limites no mesmo parâmetro. Limite do parâmetro nunca substitui o próprio T por sua interface e não introduz boxing ou construção automática. A instância requer relação estática de satisfação definida pela Etapa 06; interfaces e regras de despacho não são implementadas nesta etapa. A interface idêntica satisfaz o próprio limite; para outros tipos a relação será completada em 06. Um limite não diferencia sobrecargas com a mesma chave alfa-normalizada.

As declarações genéricas são templates estaticamente verificados, não funções que recebem valores de tipo em runtime:

- Verificar mesmo sem instanciação a gramática, assinatura, nomes, visibilidade, duplicatas, categorias que independem de tipo, validade léxica de retorno e destinos de controle, cobertura estrutural e pureza das constantes; verificar expressões/tipos independentes de T. Não esconder erro conhecido por especialização tardia.
- Registrar obrigações dependentes dos parâmetros (operadores, construtores, compatibilidade, chamada a outras funções genéricas, igualdade e propriedades de armazenamento). Por exemplo somar dois T de tipo abstrato só é válido para instâncias cujo operador e resultado sejam válidos; não prometer que todo T admite soma ou método arbitrário.
- Para cada instância requerida, substituir tipos e verificar **todo o corpo** sob o ambiente e permissões de definição, inclusive ramos não selecionados e chamadas não executadas. Conferir retorno, operadores, propriedades, limites e acesso. Erro dependente de T pode ser diagnosticado somente quando o template for requerido; incluir local da expressão e cadeia de instanciações na mensagem.
- Seleção de sobrecarga utiliza somente assinatura e limites, não a tentativa de compilar corpo dependente como filtro para voltar a candidato de pior qualidade.

Não definir genérico inseguro, reflexão sobre tipos ou seleção de comportamento baseada em classe de valor em execução. A possibilidade de restrições avançadas mais expressivas é evolução posterior.

#### S05.8.4 Especialização e controle de expansão

**Monomorfização (especialização estática)**: chave de instância = identidade de declaração + sequência ordenada de argumentos concretos canônicos. Substituir tipos no nível tipado da Tatá IR; uma instância por chave em toda a compilação, ainda que chamada por aliases de módulo diferentes ou forma inferida/explícita. Não repetir representação de tipo, corpo ou símbolo por mera grafia. A chamada não exige dicionário de tipos dinâmico. Remover código não utilizado quando seguro; agrupar implementações idênticas somente se nenhuma propriedade observável for alterada. Instâncias canônicas válidas podem ser otimizadas separadamente, inclusive inlining e eliminação provada de cópias, sem perder verificações obrigatórias.

Construir grafo de dependências de instâncias, incluindo chamadas e tipos concretos criados por análise; uma chamada conhecida em ramo não executado ainda precisa ser bem formada. Recursão ordinária/mútua com mesma chave reaproveita o nó em análise, sem reexpandir corpo infinitamente. Regra conservadora para limitar recursão polimórfica expansiva: **nenhuma chave pode alcançar, por um caminho de dependências de instanciação, outra chave distinta da mesma declaração**. Duas chaves de mesma declaração em ramos independentes são normais. A regra examina também arestas que chegam a nós já analisados (cache não muda aceitação). Antes de expandir nova dependência, detectar/diagnosticar repetição com argumentos diferentes. Ex.: f[T]→f[lista[T]] é recusada, inclusive se ramo seria pulado na execução; f[inteiro] e f[texto] chamados independentemente são válidos. É uma restrição deliberada 1.0, não algoritmo geral de provar finitude da recursão de tipos.

Reusar nó de função recursiva não significa aceitar tipo de tamanho infinito. Para nominal registro, separar grafo de instâncias e grafo de dependências inline de tamanho (seção 9). Limites de recursos do frontend (profundidade de tipo, volume de instâncias, memória/tempo) são diagnósticos controlados e reprodutíveis; valores numéricos serão estabelecidos no compilador com testes, e não transformar orçamento em comportamento de runtime. Otimização e cache não alteram semântica/aceitação. Explosão de código é risco a medir, não alegação de tamanho/desempenho.

### S05.9. Registros genéricos, defaults e reutilização de tipos

~~~tata
registro Caixa[T]:
    conteúdo: T

a = Caixa("Tatá")
b: Caixa[inteiro] = Caixa::[inteiro](42)

mostrar(a.conteúdo)
mostrar(b.conteúdo)
~~~

O registro genérico nomeia uma família nominal. Tipo escrito segue Caixa[texto]; construção inferida usa Caixa(...); construção explícita usa Caixa::[T](...). Caixa[T] antes de parênteses não é a sintaxe de construção genérica; colchetes após expressão comum significam índice. Identidade de Caixa[inteiro] e Caixa[inteiro32] é a mesma; Caixa[inteiro] e Caixa[inteiro64] distintas. Registros com campos idênticos de declarações diferentes, mesmo de módulos diferentes, continuam nominais diferentes.

O procedimento de inferência do construtor de registro usa campos fornecidos na ordem, não destino da construção, nem campos omitidos. Padrões são um sufixo constante de DEC-47, avaliados/checados contra o tipo de campo concreto. Validar todos os padrões (inclusive os não usados por uma construção), sem depender de parâmetro de valor, instância ou função de usuário. Parâmetro T que só aparece no campo omitido precisa ser fornecido explicitamente. A assinatura de função livre nunca adquire defaults por essa regra. Registro marcador sem campos que tem parâmetros genéricos necessita tipos explícitos.

~~~tata
registro Dupla[T]:
    primeiro: T
    segundo: inteiro = 0

d = Dupla("Ana")
mostrar(d.primeiro, d.segundo)
~~~

~~~tata
registro Cadastro:
    nome: texto
    ativo: booleano = verdadeiro

pessoa = Cadastro("Ana")
mostrar(pessoa.ativo)
~~~

Para cada instância, resolver campos com tipos concretos, verificar aridade de tipo, sufixo de padrões, tipos admitidos, igualdade/layout segundo Etapa 03. Valores de campos/marcadores não são avaliados antes de inicialização completa.

O grafo de tamanho inline segue campos de registro, componentes de tupla e payload de opcional, pois exigem tamanho finito conhecido em termos do tipo (os layouts dinâmicos serão Etapa 08). Texto/lista/dicionário quebram a dependência inline. Rejeitar toda dependência cíclica inline; não autorizar construções ou ciclos de vida perigosos por usar coleção dinâmica. Ex.: No[T] com filhos: lista[No[T]] não possui ciclo de tamanho inline por essa aresta, mas a mesma chave nominal é reutilizada e a implementação de armazenamento/vida ainda exige segurança. Ruim[T] com campo de tipo Ruim[lista[T]] (até dentro de lista) viola expansão polimórfica de 8.4. Métodos, construtores de classe e limitações de interface no topo serão completados em 06.

### S05.10. Mapeamento de módulos para arquivos locais

Usar as produções existentes: módulo caminho opcional, importar caminho [como alias] no prefixo. Cada segmento de caminho é IDENTIFICADOR permitido em NFC, sensível a caixa e acentos (DEC-16–17). Pontos de caminho são separadores de **identidade lógica**, não operadores de sistema de arquivos. Nada de caminhos absolutos do fonte, .., barras, aspas, extensão escrita no import, drive, variáveis de ambiente, glob, URL, busca por rede ou busca pelo diretório do módulo importador. Resolução não segue uma ordem de PATH que permita substituição acidental.

#### S05.10.1 Raízes e identidade

- Raiz de fontes explicitamente definida pelo projeto/driver; sem configuração adicional, usar o diretório do arquivo de entrada escolhido. O arquivo de entrada é identificado por seu caminho relativo dentro da raiz.
- Uma segunda raiz local é a biblioteca integrante do kit, conhecida pelo driver, com identidade e versão resolvidas offline. Reservar unicamente o primeiro segmento biblioteca para esse namespace (não é uma nova palavra-chave). Raiz de biblioteca contém diretório biblioteca. Ainda não especificar catálogo de módulos da Etapa 09.
- Para qualquer caminho lógico a.b.c, o arquivo fonte deve corresponder exatamente a a/b/c.tata dentro da raiz escolhida. Se primeiro segmento biblioteca, exigir pelo menos mais um segmento e resolver exclusivamente na raiz de biblioteca; demais na raiz de fontes. Sem tentativa de outra raiz. Arquivo de projeto não pode definir módulo com prefixo reservado; código da biblioteca só importa seu próprio namespace, não o projeto usuário.
- Finais de arquivo exatamente .tata, inclusive caixa. Cabeçalho módulo, se presente, deve corresponder a **todos** os segmentos da identidade derivada do caminho físico relativo; não renomeia arquivo logicamente. Ausente, identidade vem do caminho. Aplica-se à entrada e aos importados.
- Identidade nominal usa o caminho lógico e o símbolo declarado, não alias, caminho absoluto do computador, diretório atual, nome curto do sistema de arquivos ou URL. No grafo da compilação, um mesmo arquivo físico não pode ter duas identidades de módulo. Não depender da ordem de leitura ou da existência de duplicatas.

Exemplo de estrutura com raiz de fontes MeuProjeto:

~~~text
MeuProjeto/
  principal.tata
  calculos.tata
  utilidades/
    textos.tata
~~~

Mapeamento: principal, calculos, utilidades.textos. Na sintaxe de importação não se escreve ".tata". Módulo utilidades.textos exige utilidades/textos.tata, e não arquivo de nome literal utilidades.textos.tata. Não existe arquivo índice de pacote implícito (como pasta __init__), nem escopo de pacote pai por mera pasta. Cada arquivo é a unidade.

#### S05.10.2 Segurança e portabilidade no Windows

A documentação Win32 distingue regras de nomes e namespaces e adverte contra presumir comparação sensível a caixa no sistema de arquivos. Tatá, por DEC-16, exige identidade de símbolos sensível a caixa/NFC mesmo se o sistema abrir outra grafia. Portanto, o driver deve:

1. Validar segmentos conforme o perfil lexical (sem separadores embutidos) e rejeitar nomes de dispositivos no Windows (por exemplo CON/PRN/AUX/NUL/COM1–COM9/LPT1–LPT9, variantes de caixa; também as formas de dígitos sobrescritos reservadas pelo SO, mesmo que o léxico já as exclua). Não usar nome de dispositivo como arquivo/pasta, mesmo antes de extensão.
2. Resolver componentes dentro da raiz local aprovada e verificar grafia escalar real de cada componente, incluindo extensão. Não confiar na mera abertura bem-sucedida pelo sistema. Para cada componente solicitado, insistir em única entrada irmã com chave de portabilidade NFC(casefold Unicode 16.0.0 padrão completo do componente inteiro), e grafia NFC exatamente igual à solicitada. Esta chave adicional conservadora serve **somente para detectar colisões**, não define identidade da linguagem nem reproduz toda equivalência NTFS. Recusar colisão inclusive em volume sensível à caixa. Acentos não são removidos: acentuado e não acentuado com chaves distintas podem coexistir.
3. Aceitar somente arquivo regular dentro de raiz autorizada local (sem compartilhamento de rede), sem atravessar reparse points, junctions, links simbólicos ou namespaces de dispositivo controlados pelo projeto; a raiz física é resolvida/validada pelo driver antes da descoberta. Verificar identidade física de arquivo por handle (volume + identificador apropriado) e rejeitar aliases físicos do mesmo arquivo sob módulos distintos, inclusive hardlinks duplicados percebidos no grafo. Nunca aceitar o nome de entrada por outra identidade.
4. Abrir/ler por handles validados, manter associação ao arquivo cuja identidade foi conferida, evitar corrida de substituição entre validação e leitura. Se não for possível provar contenção, regularidade, identidade ou estabilidade necessária ao resolver, falhar com diagnóstico. Não concatenar strings e usar apenas prefixo textual de caminho como verificação de isolamento.

São **requisitos planejados de implementação**, não prova de funcionamento com NTFS, FAT, configurações de caixa, permissões ou concorrência reais. A validação desta etapa usa catálogo virtual com nomes, identidades e flags; a Etapa 10 e o plano do compilador devem testar em Windows e definir o uso exato das APIs/handles, limites de caminhos e mudanças durante compilação. Estes cuidados aplicam-se à resolução do compilador, não restringem a futura biblioteca de arquivos do programa a esta raiz do projeto.

### S05.11. Importação, acesso e grafo de dependências

#### S05.11.1 Aliases e visibilidade

Importar caminho cria um alias **local ao módulo importador** com nome do último segmento. Importar caminho como nome usa aquele alias explícito. O alias resolve para o módulo real apenas para seleção qualificada; não carrega variável, objeto ou código executado. Para utilidades.textos sem como, usar textos.nome, não utilidades.textos.nome. O ponto separa alias e símbolo, seguido de membro do valor quando o símbolo representa valor. Não reexportar automaticamente alias/transitividade. Para acessar outro módulo, importá-lo diretamente. Dois imports do mesmo módulo com aliases diferentes são permitidos e referem-se à mesma identidade; duplicar alias (mesmo com destino idêntico), conflito com declaração no módulo ou predefinido é erro. Se dois módulos têm último segmento igual, dar aliases distintos. Não fundir os grupos de funções de módulos diferentes mediante importação.

| Declaração no topo | Visibilidade |
|---|---|
| público | Exporta símbolo daquele módulo (todas as sobrecargas do grupo) |
| privado | Só acessível no módulo que declarou |
| Sem modificador | Mesmo que privado |
| Alias de importar | Nunca exportado, só ambiente da unidade |

A entrada pode usar as mesmas formas de visibilidade (público nela não torna a unidade importável; recomendar aviso). Dentro do próprio módulo é permitido acessar símbolo privado. Em outro módulo usar alias.Símbolo, inclusive para tipo nominal, construção e chamada genérica; somente interface pública de símbolos acessíveis. Não conceder acesso privado via identidade, alias, sombra ou especialização.

Exemplo: arquivo calculos.tata (analisado como arquivo_modulo).

~~~tata
módulo calculos

privado função dobro(numero: inteiro) -> inteiro:
    retornar numero * 2

público função quadrado(numero: inteiro) -> inteiro:
    retornar numero * numero

público função quadruplo(numero: inteiro) -> inteiro:
    retornar dobro(dobro(numero))
~~~

Arquivo principal.tata (analisado como arquivo_entrada):

~~~tata
importar calculos como calc

mostrar(calc.quadrado(5))
mostrar(calc.quadruplo(3))
~~~

Acesso calc.dobro(...) é erro por privacidade. O uso de dobro dentro da função pública é legítimo; encapsulamento do símbolo permanece. Métodos e visibilidade de membros de classe/registro não são decididos por estas regras de topo.

#### S05.11.2 Interfaces públicas de módulos

Uma assinatura exportada (parâmetros, resultado, limites de genéricos), tipo de constante pública e campos declarados públicos de tipo exportado não podem expor tipo nominal inacessível ao consumidor, inclusive dentro de opcional/lista/tupla/outro tipo parametrizado. Um registro público tem seus campos acessíveis segundo DEC-47; todos os tipos de seus campos precisam ser públicos quando nominais. Rejeitar vazamento de tipo privado com localização e sugestão apropriada. O fato de o módulo consumidor ainda não ter importado o módulo de um tipo público não implica que esse tipo seja privado; a identidade é determinada e o consumidor pode importar o módulo de definição se quiser nomear o tipo. Não há reexportação automática de nomes por mencionar tipo público em resultado. A Etapa 06 completará exposição de bases, interfaces e membros.

A compilação inicial é a partir de fonte disponível localmente; consumidor da API pode usar uma função genérica pública cuja implementação chama auxiliar privado do módulo de definição, sem tornar o auxiliar chamável pelo consumidor. Tipos e resolução de nomes dentro da instância mantêm ambiente de definição e direitos daquele módulo. Não fazer substituição textual no fonte do importador nem procurar nome dependente no ambiente do chamador. Uma API de módulo estável de fonte é objetivo; formato binário/ABI estável entre versões permanece fora da 1.0 (DEC-13).

#### S05.11.3 Dependências, descoberta e inicialização

Grafo dirigido de importação: vértices identidades lógicas e arestas importador → importado. Descobrir todos os imports explícitos transitivamente, mesmo não usados. Analisar arquivos pela forma de entrada/módulo correta. Rejeitar import do arquivo de entrada, autoimportação e qualquer ciclo de importação em 1.0; diagnóstico com cadeia de caminhos/locais. Biblioteca e projeto respeitam a precedência de raiz. Recursão de funções dentro de um módulo não é ciclo de módulo. Para dependências compartilhadas (diamante), carregar/analisar cada módulo uma vez por identidade e verificar seu conteúdo/visibilidade uma vez, especializando as funções apenas conforme necessário. Ordem de análise determinística: dependências antes de importadores, DFS por identidades em ordem de escalares Unicode canônicos, visitar nós raiz em ordem canônica se houver mais de um no conjunto; o caminho ou horário da descoberta não participa da resolução.

Não há fase de execução de topo de módulos de biblioteca na 1.0. Declarações de classes não constroem instâncias ao importar; construção ocorre em chamada, detalhes 06. Constantes e padrões continuam computações de compilação. Não executar código de usuário, scripts de módulos/pacote, plugins de build ou acesso à rede para resolver importações. Driver guarda identidades e digests de fontes/kit/opções semânticas para builds incrementais futuros; modificação de interface pública ou conteúdo relevante invalida cache dependente inclusive template genérico. Formato de cache/manifesto e distribuição serão Etapa 09. Não congelar formato binário agora.

### S05.12. Constantes de módulo, padrões de campos e ciclos

Constantes top-level tornam-se visíveis desde coleta de símbolos da unidade, inclusive antes de sua posição textual. Tipos podem ser anotados ou inferidos conforme DEC-37–40, mas inferência e avaliação precisam completar com dependências resolvidas. A dependência de constante/padrão de campo inclui todos os símbolos de constante que lê, também referências em operandos/ramos puros que não serão avaliados, e padrões de campos necessários à construção constante (inclusive recursivamente nos tipos concretos). Quando um padrão é declarado, ele próprio tem obrigações de tipo e pureza a validar ainda que não seja utilizado. Resolver dependências pelo ambiente de definição; em padrão genérico, considerar a chave de instância concreta. Não acessar variável/parâmetro de valor, módulo como valor, função arbitrária ou efeito de I/O. Não permitir função de usuário ser constante somente por conter retornar literal; DEC-40 não foi ampliada.

Construir grafo de dependências entre nós de constante e padrões materializados. Se houver ciclo, erro de compilação com cadeia, mesmo quando algum operando teria curto-circuito na avaliação: o ciclo estrutural impede resolver dependências/tipos pela regra mínima. Um DAG é avaliado dependências primeiro, com ordem determinística por identidade e nomes (sem efeito observável de execução). Falha em expressão constante efetivamente avaliada é diagnóstico, não valor parcial; curto-circuito sem ciclo continua DEC-59. Aplicar igualmente regras de elegibilidade, representação, faixa e igualdade. Limites de recursos do avaliador de compilação não se tornam limites implícitos indefinidos de runtime.

~~~tata
constante dobro = base * 2
constante base = 6

função resposta() -> inteiro:
    retornar dobro

mostrar(resposta())
~~~

Exemplo de referência posterior a uma constante do mesmo módulo. A forma local é distinta: constante dentro de bloco só aparece depois da declaração, não se coleta de modo antecipado (DEC-39/DEC-61). Padrões de campos podem consultar constantes do módulo, inclusive declaradas depois, se o grafo permite. O projeto não tem globais mutáveis ou ordem de construção de objetos de topo por arquivo importado. Se um programa necessita estado partilhado entre funções, passar e retornar explicitamente dados; composição e objetos controlados serão Etapa 06/08.

### S05.13. Projeto integrador de referência — cálculo de subtotal

Dois arquivos de uma unidade de entrada e um módulo local; sem rede ou classes. Os valores de preço estão em centavos (inteiros), evitando pretender aritmética monetária exata com decimal binário. Os exemplos são fonte especificada, não executáveis nativos.

Arquivo vendas.tata:

~~~tata
módulo vendas

público registro Item:
    nome: texto
    preco_centavos: inteiro64
    quantidade: inteiro32

público função subtotal(item: Item) -> inteiro64:
    retornar item.preco_centavos * inteiro64(item.quantidade)

público função total(itens: lista[Item]) -> inteiro64:
    acumulado: inteiro64 = 0
    para item em itens:
        acumulado += subtotal(item)
    retornar acumulado
~~~

Arquivo principal.tata:

~~~tata
importar vendas

carrinho = [
    vendas.Item("Caderno", 1000, 2),
    vendas.Item("Caneta", 250, 4)
]

mostrar("Total em centavos:", vendas.total(carrinho))
~~~

Saída esperada, não execução Tatá: Total em centavos: 3000, mais LF lógico. Overflow continua verificado (DEC-32/44). Não há precisão decimal financeira prometida. O exemplo usa os recursos acumulados das etapas, valores compostos, módulo e rotina, sem antecipar OO ou banco de dados.

### S05.14. Representação interna e fronteira com as próximas etapas

Sequência planejada de análise:
1. Lexer/parser (TATA-GRAM-02) e descoberta segura de módulos.
2. Coleta de símbolos, aliases e assinaturas; identidade nominal e validação de visibilidade.
3. Validação de dependências, constantes/padrões e tipos.
4. Resolução léxica/categorias, inferência contextual, aplicabilidade de sobrecargas e classificação; grafo de chamadas/instâncias e verificação de todos os corpos concretos.
5. Análise de cobertura e transferências, efeitos e estabilidade de lugares; construir Tatá IR com tipos concretos, operações, conversões e blocos. Etapa 08 completa obrigações de propriedade e limpeza em arestas.
6. Otimizações válidas e backend LLVM/LLD AOT Windows x64; saída nativa, não implementada nesta etapa.

IR semântica comum para identidade(42) e identidade::[inteiro32](42), se mesma declaração selecionada:

~~~text
id_decl = principal.identidade[1]
chave_inst = (id_decl, inteiro32)
arg0 = materializar_inteiro(42, inteiro32)
res = chamada_direta(chave_inst, arg0) : inteiro32
~~~

Não emitir uma segunda linguagem intermediária para forma explícita/detalhada. A chave acima é conceitual, não mangling final. A IR preserva símbolo/instância, posição no fonte, razões de seleção, conversões, tipo de retorno, vida de argumentos/temporários, destino de retorno e limpeza. Erro de chamada/retorno não é reinterpretado como memória crua ou valor default. Para retornos agregados, escolher registradores, slot oculto de retorno ou outro mecanismo conforme ABI/layout/posse definido em 08; não prometer cópia gratuita, chamadas inline ou eliminação de pilha antes de medir. Ligação de módulos e eliminação de código morto preservam símbolos internos, referências necessárias na compilação e efeitos. Não requerer interpretador ou resolução dinâmica de módulo em runtime. Inspeção (07) deve explicar nome resolvido, argumentos de tipo, conversões e eventuais cópias/movimentos, e nunca alterar seleção silenciosamente.

### S05.15. Diagnósticos específicos e critérios de boa formação

Manter códigos anteriores E (compilação) e F (falha observada na execução). Novos códigos desta etapa:

| Código | Condição |
|---|---|
| TATA-E0501 | Declaração, assinatura, categoria de tipo, nome protegido ou alias duplicado/incompatível; visibilidade divergente de grupo |
| TATA-E0502 | Forma de retornar incompatível com vazio ou resultado obrigatório |
| TATA-E0503 | Caminho normal até o fim de função com resultado sem retornar valor |
| TATA-E0504 | Nome qualificado/categoria de símbolo inacessível, privado, não chamável, não denotando valor |
| TATA-E0505 | Nenhuma assinatura aplicável, inclusive construção genérica; detalhar motivos/argumentos |
| TATA-E0506 | Parâmetros genéricos, aridade, inferência, limite ou instanciação de tipo inválidos (incluindo motivo de candidato) |
| TATA-E0507 | Várias assinaturas não dominadas |
| TATA-E0508 | Módulo/caminho, grafia, identidade física, prefixo ou contenção inválidos |
| TATA-E0509 | Ciclo de importação ou tentativa de importar a entrada |
| TATA-E0510 | Ciclo de dependências de constante/padrão |
| TATA-E0511 | Tipo privado exposto por interface pública |
| TATA-E0512 | Expansão polimórfica entre duas chaves da mesma declaração pelo caminho de dependências |

Leitura de vínculo de valor inexistente/local fora de escopo conserva E0305; erros de campo, sufixo de padrões, aridade de construção de registro e ciclo inline conservam E0310. E0504 é para resolução de símbolo/categoria, acesso e chamada inválidos. Atribuição a constante, falhas de conversões e tipos, retorno no topo, saídas de controle inválidas, falha de argumento/resultado e falhas do I/O usam famílias das Etapas 03–04. Exaustão da pilha/heap, descarte na falha, forma de propagação e códigos adicionais de runtime continuam Etapa 08. Limites de recursos do frontend e diagnósticos completos terão critérios na Etapa 10. Sugerir conversão explícita somente se há conversão segura/verificada, nunca recomendar esconder falha.

Exemplo futuro, não emitido por compilador existente:

~~~text
erro [TATA-E0507]: chamada escolha(1) é ambígua
  motivo: o literal inteiro pode ser materializado em inteiro8 ou inteiro16;
          nenhum candidato oferece correspondência autônoma ou alargamento melhor
  candidatos: escolha(valor: inteiro8)
              escolha(valor: inteiro16)
  sugestão: escreva escolha(inteiro8(1)) se pretende usar inteiro8
~~~

Exemplo de retorno incompleto:

~~~text
erro [TATA-E0503]: a função resultado pode terminar sem retornar inteiro32
  motivo: o caminho em que a condição é falsa alcança o fim do corpo
  sugestão: devolva um inteiro também nesse caminho
~~~

Não aceitar função não vazia por preencher com zero ou ausência. Não decidir ambiguidade por ordem de declaração, tentativa de executar candidato, privilégio de importação ou tipo de destino.


---

## S06 — Orientação a objetos

**Origem:** Tata_Etapa_06_Orientacao_Objetos_v0.6.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S06.1. Modelo de tipos e identidade do objeto

| Conceito | Contrato |
|---|---|
| registro | Produto nominal com semântica por valor (DEC-46–47); sem métodos de usuário/herança nesta gramática |
| classe | Tipo nominal de referências controladas, com instâncias dotadas de identidade lógica |
| interface | Tipo nominal de visão de referência para objeto que satisfaz contrato; não cria objeto |
| abstrata classe | Classe com instâncias somente por tipos derivados concretos |
| opcional[C] | Ausência explícita ou referência válida de tipo C; não um C inválido |

Cada construção bem-sucedida Classe(...) produz identidade nova. A identidade do objeto sobreviverá a conversões de visão, cópias de referência e mudanças de armazenamento permitidas. Não expor endereço, ponteiro cru, identificador numérico de memória ou operações de liberação manual ao código seguro. Uma referência de classe/interface não é nula, nem pode apontar para objeto incompleto ou destruído; ausência é representada por opcional. Uma instância tem classe concreta dinâmica fixada na construção e cada expressão/vínculo tem tipo estático fixo (DEC-31 e DEC-39).

Atribuição, parâmetro, resultado e leitura de um valor de classe/interface copiam logicamente a referência, não clonam a instância. Modificar campo do mesmo objeto por uma referência válida é observável nas outras. Atribuição de novo valor de referência a um vínculo não altera outro vínculo. Texto/registro/lista/dicionário/tupla/opcional preservam sua semântica de valores; componentes que sejam referências de classe são copiados como referências, não como árvores de objetos clonados. Movimentos/eliminação de cópia física só preservando valores e vidas observáveis. Recursos exclusivos não copiáveis continuam depender de prova ou rejeição na Etapa 08.

~~~tata
registro Dados:
    valor: inteiro

classe Caixa:
    público valor: inteiro = 0

a = Dados(10)
b = a
b.valor = 20
mostrar(a.valor, b.valor)

x = Caixa()
y = x
y.valor = 7
mostrar(x.valor, x == y)
z = Caixa()
mostrar(x == z)
~~~

Saída lógica esperada: 10 20; 7 verdadeiro; falso, uma linha por mostrar. O tipo registro copia o valor; o vínculo y preserva a identidade de x. Essa distinção não prediz alocação em pilha/heap, tamanho de handle, estratégia de compartilhamento ou custo de operações nativas. Etapa 08 deve definir mecanismo seguro para o contrato, inclusive referências em compostos, ciclos, liberação e exaustão de recursos. Não há exigência de coletor global obrigatório em todo programa, nem promessa de que todos os objetos cabem na pilha.

Identidade nominal de tipo usa módulo de declaração, declaração e parâmetros concretos canônicos. Dois tipos com mesmos campos/métodos, mas declarações distintas, não são iguais por estrutura. Não há raiz universal obrigatória de classes, reflexão dinâmica ampla, metaclasses ou substituição de layout em runtime.

### S06.2. Sintaxe de classe e categorias de membros

~~~tata
classe Pessoa:
    privado nome: texto
    privado idade: inteiro

    público construtor(nome: texto, idade: inteiro):
        este.nome = nome
        este.idade = idade

    público função apresentar():
        mostrar("Nome:", este.nome)
        mostrar("Idade:", este.idade)

pessoa = Pessoa("Ana", 21)
pessoa.apresentar()
~~~

Manter a forma EBNF de classe/interface/registro da Etapa 02. Cabeçalho de classe pode ter parâmetros genéricos, uma única base em herda e zero ou mais interfaces em implementa. Interface pode herdar várias interfaces. Todos os tipos de cabeçalhos, campos, parâmetros e resultados são resolvidos estaticamente no ambiente da declaração (DEC-73, DEC-82–84). O corpo possui campos tipados, constantes tipadas, construtores de nome reservado e métodos. passar permite corpo sem membros. Não há declarações de tipo/função local aninhadas, blocos arbitrários de execução dentro da classe, propriedades automáticas get/set, modificador estático de campo mutável, eventos, operadores de usuário, finalizadores explícitos ou genéricos de construtor próprios nesta revisão.

| Membro | Forma | Natureza |
|---|---|---|
| campo | nome: Tipo ou nome: Tipo = expr | Estado de cada instância, mutável |
| constante | constante nome: Tipo = expr | Valor de compilação de classe, sem estado mutável por instância |
| construtor | construtor(...) : bloco | Inicialização em cadeia, resultado de construção controlado |
| método comum | função ... : bloco | Chamada direta segundo tipo estático |
| método virtual | virtual função ... : bloco | Novo slot de despacho polimórfico |
| sobrescrita | sobrescrever função ... : bloco | Implementação de slot herdado |
| método abstrato | abstrata função ... sem corpo | Slot que requer implementação |
| método estático | estática função ... : bloco | Rotina ligada à declaração, sem receptor |

Omitir visibilidade de membro, inclusive construtor explícito, equivale a privado; exceções são requisitos de interface, que são públicos por definição, e construtor zero-argumento sintetizado (público). Tipos de topo seguem DEC-91 (privado ao módulo por padrão), não confundir com privacidade interna da classe. A ausência de anotação de resultado de método equivale a vazio (DEC-71). Parâmetros e locais preservam escopos estáticos. A chamada de função de topo não recebe um objeto implícito.

### S06.3. Campos, padrões e constantes de classe

#### S06.3.1 Campos de instância

Campos exigem tipo armazenável resolvido e nome único. Não inferir tipo de um campo a partir de seu inicializador. Sem inicializador, sua inicialização é obrigação de cada construtor. Não usar preenchimento de memória, zero padrão, ausente ou valores artificiais. A possibilidade de valor ausente de opcional não inicializa automaticamente o campo.

Inicializador de campo de instância, quando escrito, é uma **expressão de construção pura** avaliada para cada instância, na ordem de declaração dos campos próprios, depois da parte base inicializada e antes do restante do corpo do construtor atual. Admitir expressões puras da seção de constantes DEC-40, estendidas com literais de lista/mapa e produtos/alternativas de componentes de construção pura (tupla, opcional, registro por construção com campos/padrões válidos). Tipos esperados, conversões e operações continuam os de 03–06; padrão dependente de T só é válido na instância se satisfizer o tipo concreto. Não chamar função de usuário (incluindo métodos), construir instância de classe, ler objeto/variável mutável, usar este/ancestral, parâmetro de construtor, I/O, arquivo, relógio ou rede no inicializador. Um tipo de referência em opcional ausente ou coleção vazia é permitido: isso não cria objeto. Para construção de outros objetos e operações com efeitos, usar corpo do construtor. Constantes de módulo/classe puras e acessíveis podem ser utilizadas.

A regra permite lista/mapa mutável com inicialização nova por objeto, não os torna constantes de compilação da Tatá. Falha de avaliação de um inicializador de campo que não é declaração constante ocorre quando avaliado na construção; literal/tipo inválido permanece erro de compilação. Uma expressão pura pode exigir alocação/verificação de domínio. Não compartilhar mutabilidade de padrões entre instâncias (podem compartilhar armazenamento imutável de modo equivalente por prova).

~~~tata
classe Grupo:
    privado membros: lista[texto] = []

    público função adicionar(nome: texto):
        este.membros.adicionar(nome)

    público função quantidade() -> natural64:
        retornar tamanho(este.membros)

a = Grupo()
b = Grupo()
a.adicionar("Ana")
mostrar(a.quantidade(), b.quantidade())
~~~

Saída esperada: 1 0. Diferentes instâncias têm membros lógicos independentes, ainda que o compilador elimine alocações/cópias quando seguro.

#### S06.3.2 Constante de classe

Uma declaração constante no corpo é um símbolo estático de compilação, resolvido por Classe.NOME (qualificação de módulo quando aplicável). Não ocupa slot de campo mutável por objeto. Tipo e expressão obedecem DEC-40, incluindo avaliação pura de compilação, tipos constantes elegíveis e ausência de referência de classe/interface ou composto que a contenha. Constantes de classe têm tipo escrito obrigatório pela gramática. Acesso segue visibilidade; não ler/escrever constante por objeto; não criar sombra implícita de campo. A avaliação se integra ao grafo de constantes/padrões DEC-93, incluindo dependências qualificadas, visibilidade e ciclos. Não há inicialização estática dinâmica. Em classe genérica, sua constante deve ser independente de todos os parâmetros de tipo (inclusive menções em expressões); possui valor por declaração, não por instância de tipo. Isso preserva sintaxe atual de acesso Classe.CONST sem aplicação de tipos em posição de expressão.

~~~tata
classe Medidas:
    público constante DOBRO: inteiro = 2

    público estática função duplicar(valor: inteiro) -> inteiro:
        retornar valor * Medidas.DOBRO

mostrar(Medidas.DOBRO, Medidas.duplicar(6))
~~~

### S06.4. Encapsulamento e ambientes de membros

#### S06.4.1 Regras de acesso

| Visibilidade | Acesso ao membro |
|---|---|
| público | Código que possui visão estática acessível do tipo e operação permitida |
| privado (padrão) | Código lexicamente declarado na mesma declaração de classe do membro, não por estar no mesmo módulo |
| protegido | A própria declaração; ou código de classe derivada cujo tipo concreto é subtipo da classe que declarou o membro, com regra do receptor |

Código de mesma declaração genérica pode acessar membro privado de outra parametrização dessa mesma declaração, sem converter tipos incompatíveis ou identidade. Para acesso protegido por uma classe derivada D a membro de B, exigir relação concreta D subtipo de B. Para acesso de instância comum, o tipo estático do receptor deve ser D ou subtipo de D (inclui este). Seleção explícita ancestral.campo/ancestral.método sobre o receptor atual usa regra especial de vista base. Membro estático protegido é selecionável pelo nome da declaração base a partir de contexto derivado válido, sem receptor. Constante de classe genérica independente de tipos é acessível à classe derivada de alguma instância da declaração. Construtor protegido pode ser usado pela própria declaração e por descendente através da cadeia ancestral(...), não para criar diretamente uma instância base a partir de código externo da classe. Privado de classe base não é acessível a descendente. Visibilidade do tipo de topo e módulo ainda precisa ser satisfeita.

~~~tata
classe Contador:
    privado valor: inteiro = 0

    público função incrementar():
        este.valor += 1

    público função obter() -> inteiro:
        retornar este.valor

contador = Contador()
contador.incrementar()
mostrar(contador.obter())
~~~

contador.valor de fora da classe é erro de acesso. Código da classe pode ler/escrever campo privado inclusive de outra referência da própria declaração conforme tipo. Não tratar privacidade como criptografia ou barreira de segurança contra binários externos/depuração; é regra de autorização estática da linguagem. Não vazar tipos privados no contrato de classe pública (seção 4.3).

#### S06.4.2 Identidade e lookup de membro

Membro de instância exige receptor de classe/interface; campo exige visão de classe que declara ou herda aquele campo. Interface expõe só requisitos de método. Resolver membros pela identidade e pelo **tipo estático** do receptor, nunca procurar campo/método adicional por classe dinâmica. Métodos são grupos chamáveis, não valores de tipo função. Constantes e métodos estáticos exigem nome de tipo, não objeto. Nomes de membros são qualificados e podem coincidir com predefinidos globais; isso não redefine uma palavra/intrínseca no escopo inicial. Não usar membros sem qualificação implícita: dentro da classe escrever este.nome, ancestral.nome ou Classe.nome, ou outro receptor explícito. Nome simples consulta a regra de escopo da Etapa 05 (parâmetros, locais, módulo, tipo e núcleo), não cria captura de campo.

A resolução distingue alias de módulo, nome de tipo, valor, grupo de método e seletor base. Não reinterpretar variável que sombreia nome de tipo/módulo quando a seleção não for válida. Em código como util.Pessoa(...) o primeiro ponto seleciona símbolo público de util (DEC-91); se o resultado de construção é usado em .apresentar(), esse ponto usa membro de objeto.

Um nome não pode ser campo/constante e grupo de métodos na mesma classe. Entre campos, constantes e grupos herdados, **proibir ocultação**, inclusive de membros privados ou estáticos de ancestrais. Só permitir repetir nome de método de instância herdado não privado ao acrescentar sobrecarga de assinatura diferente ou sobrescrever slot existente, respeitando a categoria/visibilidade do grupo. Acesso por tipo base não ganha sobrecargas de declarações derivadas. Um membro estático só é encontrado por nome da classe que o declarou; não herdar esse lookup nem usar instância para chamar estático. Estas regras conservadoras evitam ocultações ambíguas e não antecipam um operador new/ocultar inexistente.

#### S06.4.3 Módulos e API nominal

Aplicar DEC-91 transitivamente a classes/interfaces públicas: base de classe, interfaces implementadas/herdadas e argumentos de tipos de suas assinaturas públicas/protegidas, campos públicos/protegidos, limites, parâmetros/resultados de construtores exportáveis devem ser acessíveis ao consumidor. Pode usar internamente tipo privado em campo/método privado ou corpo de método público. Tipo de classe pública que herda uma classe nominal privada é erro, mesmo se não houver campo público dessa base. Interface pública não herda interface privada. Proteger nomes resolvidos e permissões do módulo/classe de definição também em especializações genéricas; consumidor não recebe acesso adicional por instanciar método genérico público.

Uma função pública pode retornar visão de interface pública de uma classe concreta privada, sem expor a classe em sua assinatura e sem tornar tipo privado nomeável fora do módulo. O requisito estático deve ser público; execução usa corpo concreto por tabela competente, não acesso público ao tipo concreto. Exemplo no módulo e na entrada da seção 13.

### S06.5. Referências este e ancestral

este é expressão de referência para o receptor atual de método de instância já construído, de tipo estático da classe lexical especializada. O vínculo implícito não admite atribuição/revinculação; usar campos mutáveis. Pode passar ou retornar este em método de instância ordinário, mantendo as garantias de vida e identidade. Não existe receptor implícito em métodos estáticos, funções livres, entrada, inicializadores de campo ou constantes. Não permitir este(...) como delegação entre construtores nesta versão. Qualquer uso de este sem receptor válido é erro contextual.

ancestral é seletor especial da parte base da mesma instância, **não um valor armazenável** nem segunda instância. Dentro de método comum de instância da classe derivada, ancestral.campo seleciona campo visível na vista estática da base imediata (inclusive membros de seus ancestrais já presentes nessa vista). ancestral.metodo(...) resolve sobrecarga nessa vista e chama diretamente a implementação concreta selecionada, sem novo despacho virtual daquele slot. O corpo chamado conserva o mesmo objeto receptor e seu próprio contexto léxico; se esse corpo fizer chamada por este a método virtual de objeto completo, o despacho dessa outra chamada se mantém normal. Não chamar corpo inexistente de método abstrato através de ancestral. ancestral sozinho, ancestral como argumento, atribuição a ancestral, seleção fora de método/construtor, em classe sem base ou em método estático são erros. A forma ancestral(...) só significa encadeamento inicial de construtor (seção 6); ela não pode ser chamada como método comum nem em expressão.

~~~tata
classe Mensagem:
    público virtual função conteúdo() -> texto:
        retornar "Base"

classe Saudação herda Mensagem:
    público sobrescrever função conteúdo() -> texto:
        retornar ancestral.conteúdo() + " e derivada"

mensagem: Mensagem = Saudação()
mostrar(mensagem.conteúdo())
~~~

O objeto é Saudação e o vínculo tem tipo Mensagem. A chamada virtual seleciona a implementação de Saudação, que chama a implementação concreta de Mensagem pelo seletor ancestral. Saída lógica: Base e derivada.

### S06.6. Construção de objetos

#### S06.6.1 Chamada e sobrecarga

A forma Classe(args) constrói novo objeto. Não é cast nominal, conversão de endereço nem cópia automática de objeto ao receber uma referência como argumento. Selecionar construtor pela regra estática DEC-78–81 estendida à subtipagem (seção 10). Construtores têm parâmetros posicionais tipados, sem tipo de resultado escrito, sem genéricos próprios, sem método virtual e sem herança de assinaturas de construtor. Somente classe concreta é construível pelo usuário; construtor de classe abstrata pode participar do encadeamento de classe concreta. Interfaces e registros têm suas próprias regras (interface não constrói; registro usa DEC-88).

Construtores podem ser sobrecarregados por assinatura canônica, uniforme visibilidade do grupo e aridade exata; não por nomes de parâmetro. A omissão de construtor no tipo gera candidato de zero argumentos público exclusivamente quando **nenhum** construtor foi declarado. Esse candidato é verificado como se tivesse corpo passar, com cadeia ancestral/defaults; se não puder inicializar todos os campos ou chamar base válida, a declaração/especialização é mal formada. Nunca oferecer zero-argumento implícito junto a construtor explícito. Não inventar inicialização de campo. Construtor não é método chamado por uma instância pronta; objeto é construído uma vez.

~~~tata
classe Ponto:
    privado x: inteiro
    privado y: inteiro

    público construtor(x: inteiro):
        este.x = x
        este.y = 0

    público construtor(x: inteiro, y: inteiro):
        este.x = x
        este.y = y

    público função coordenadas() -> tupla[inteiro, inteiro]:
        retornar (este.x, este.y)

p = Ponto(3)
q = Ponto(3, 4)
mostrar(p.coordenadas(), q.coordenadas())
~~~

#### S06.6.2 Encadeamento de base e ordem

Uma classe sem base não pode chamar ancestral(...). Em classe derivada, exatamente uma cadeia válida à base imediata deve ocorrer antes de qualquer inicialização própria:

- Se o construtor contém ancestral(args), deve ser primeira instrução efetiva do corpo raiz (ignorar comentários/linhas vazias, não passar ou outra instrução). Não pode ser expressão aninhada, repetida, condicional, dentro de laço, argumento ou própria função comum. Validar sua chamada mesmo em trecho inalcançável. Não permitir este(...) como salto a outro construtor da mesma classe.
- Os argumentos de ancestral são avaliados da esquerda à direita, contexto dos parâmetros do construtor selecionado pelo tipo base concreto. Podem consultar parâmetros recebidos, constantes e valores/operar sobre outros objetos plenamente construídos, não o objeto pendente (nem campo próprio/base, este/ancestral usados como dados).
- Se não há chamada explícita, inserir ancestral() somente se o base tem assinatura zero-argumento acessível pela regra de cadeia; senão rejeitar e sugerir explicitar chamada compatível.
- Construtores de base não são herdados como opções de construção do tipo derivado. A cadeia usa a ordem definida pelos cabeçalhos de herança e seleção estática.

A sequência semântica completa é: resolver a assinatura; avaliar/adaptar os argumentos externos uma vez em ordem; reservar uma nova identidade/recurso de construção ainda pendente; avaliar argumentos da primeira etapa base e executar recursivamente a construção da subparte base; materializar padrões dos campos próprios na ordem declarada; executar instruções restantes do corpo; verificar completude lógica e terminar aquela parte. A raiz e cada derivada não criam identidades de objeto separadas. Só depois de **toda** a cadeia concluída normalmente a expressão de construção produz referência publicável, com classe dinâmica final. Se algum passo falhar, não atingir etapas seguintes nem produzir referência parcial. Esta descrição não fixa se alocação física ocorre na pilha, heap ou é eliminada por análise; o contrato semântico preserva efeitos e falhas.

~~~tata
classe Item:
    protegido nome: texto

    protegido construtor(nome: texto):
        este.nome = nome

    público função nome_item() -> texto:
        retornar este.nome

classe Produto herda Item:
    privado preço: inteiro64

    público construtor(nome: texto, preço: inteiro64):
        ancestral(nome)
        este.preço = preço

    público função preço_item() -> inteiro64:
        retornar este.preço

p = Produto("Caderno", 1500)
mostrar(p.nome_item(), p.preço_item())
~~~

Saída esperada: Caderno 1500. Nenhuma tentativa de inferir argumentos de base a partir de nomes coincidentes. O método nome_item é herdado e chamado diretamente (não virtual). Preço usa inteiro em centavos.

### S06.7. Inicialização definida e segurança durante construção

#### S06.7.1 Estado pendente, restrições e completude

Durante qualquer construtor (inclusive base já com seus próprios campos completos), este designa receptor **pendente de construção final**, com conjunto de campos inicializados rastreável. Não permitir usar este ou ancestral como valor de referência comum. Permitir apenas:

- seleção de campo válido de este e seleção de campo permitido de ancestral depois de base completa;
- atribuição a campo de instância mutável, com compatibilidade, reservas e atualização segura;
- leitura de campo garantidamente inicializado no ponto de uso, incluindo acesso posterior a seus membros/elementos conforme o tipo;
- ancestral(...) na posição e condições de seção 6.2.

Proibir publicar/passar/copiar ou armazenar a referência pendente, retorná-la, envolvê-la em opcional/registro/coleção, capturá-la ou usá-la como receptor de chamadas de método (virtual, não virtual, estático por objeto ou ancestral.método). A restrição é léxica e vale até o retorno de todo construtor, inclusive se campos próprios já inicializados ou a classe é a mais derivada. Evita chamar override que observaria campos de parte não construída e evita escapar referência antes da subparte final. Uma referência de campo a **outro** objeto já completo pode ser usada como valor e chamar métodos desse outro objeto após inicialização garantida daquele campo; permitir este.motor.ligar(), mas não este.ligar() em construtor. Não há caminho para alias da identidade pendente chegar a esse outro objeto pela linguagem segura: proibição cobre expressões de argumentos, helper, conversões, compostos e todas as alternativas. Fronteiras nativas confiáveis futuras também devem respeitar a garantia.

Para atribuição simples este.campo = expressão, o campo ainda não inicializado pode ser destino, mas não fonte de leitura antes da avaliação e sucesso; em caso de falha não marcar como inicializado. Depois da primeira inicialização válida é campo mutável ordinário. Operação composta ou atribuição através de membro/índice de seu conteúdo exige inicialização anterior do campo que é lido para alcançar o lugar. Campo de base está inicializado ao terminar seu construtor; acesso a base ainda respeita visibilidade. Construção só termina normalmente com todos os campos (herdados e próprios) válidos. Não permitir campo não inicializado por falha de prova de fluxo. retornar sem expressão permite terminar parte atual apenas se completo; retornar expressão é inválido em todo construtor. A classe construtível sem resultado armazenável declarado produz objeto por contrato da expressão Classe(...) e não pelo valor de retornar do corpo.

~~~tata
classe Sinal:
    público ativo: booleano

    público construtor(inicial: booleano):
        se inicial:
            este.ativo = verdadeiro
            retornar
        este.ativo = falso

sinal = Sinal(verdadeiro)
mostrar(sinal.ativo)
~~~

#### S06.7.2 Análise de fluxo para inicialização

Construir grafo de fluxo estático após resolução de tipos/seletores, com identidades de campos (não apenas nomes), entrada inicializada pela cadeia de base e padrões próprios, arestas de sucesso, leitura, escrita, transferências e saídas. Para a cadeia herdada exigir sua própria prova de completude. Avaliação de RHS lê primeiro quaisquer campos usados; marca escrita somente na aresta após avaliação e conversão com sucesso. Acesso a campo por leitura, composto, seleção de elemento ou argumento usa conjunto no ponto de uso.

Usar análise de atribuição definida ("must"): no nó de entrada, conjunto S = campos herdados + campos próprios com padrões já avaliados com sucesso; estado de cada nó alcançável é interseção dos estados das arestas predecessoras alcançáveis (encontro de caminhos). Transferência normal adiciona campos definidos por escritas válidas; não remove bit por atribuição de substituição, que mantém valor anterior válido caso falhe. Iterar estados até ponto fixo para ciclos de fluxo. Atingir retorno sem expressão ou fim normal exige que S contenha todos os campos do objeto até a parte atual. Leitura no ponto alcançável exige bit de campo; não estimar pelo valor dinâmico de outra variável. Aresta de falha não chega à saída bem-sucedida da construção. Um construtor que diverge estruturalmente sem saída normal não publica objeto, mas ainda exige que leituras/efeitos alcançáveis sejam seguros.

Reusar CFG e provas conservadoras de Etapa 04–05 (DEC-59/61–69 e DEC-77): se/senão, laços, escolha, retornar, continuar/parar com alvos; na decisão de alcançabilidade admitir simplificação pelas condições booleanas literais já normativas, não por otimizações ou heurística de valores. Laços enquanto podem executar zero vezes salvo prova literal da condição; para/repetir contagem admitem caminho zero para a prova mínima, e repetir pós-teste executa corpo antes de condição. Escolher sem padrão mantém caminho não selecionado. Encontros tratam separadamente saídas abruptas; continuar retorna ao destino léxico e não garante inicialização na saída. Verificar tipos, nomes, categorias, acesso, regras de publicação/encadeamento em todos os nós, inclusive inalcançáveis. Prova de inicialização exige leitura válida nos caminhos estruturalmente alcançáveis; não usar compilação otimizada para aceitar programa rejeitado no perfil comum.

Exemplo de falha planejada:

~~~text
classe Incompleta:
    privado valor: inteiro
    público construtor(ativa: booleano):
        se ativa:
            este.valor = 10

erro [TATA-E0610]: o construtor pode terminar sem inicializar valor
motivo: quando ativa é falso, o campo não recebe valor
sugestão: atribua o campo em todas as alternativas ou declare seu padrão
~~~

Não é saída medida de compilador real. A rejeição ocorre mesmo que todos os chamadores atualmente passem verdadeiro, pois o tipo/assinatura devem ser válidos de modo geral. 

#### S06.7.3 Falha e limpeza de construção

Em falha de argumento externo não reservar objeto; em falha após início da construção, nenhum caminho devolve/publica referência ao pendente. Descartar de forma segura apenas os recursos efetivamente inicializados, incluindo subpartes já construídas; temporários, substituições e liberações têm obrigações de propriedade rastreadas em IR. Não descartar memória de campo não inicializado como se fosse valor de T. Não permitir leitura de parte depois de falha. Efeitos anteriores em objetos externos/I/O permanecem conforme DEC-58/60; construção não é transação que reverte mundo externo. A ordem física, mecanismo de falha/propagação, alocação e tratamento de exaustão ficam em 08, com necessidade de testes nativos. Nesta etapa verifica-se em modelos lógicos a máscara de campos e publicação, não a ausência real de vazamento ou dupla liberação.

### S06.8. Métodos, herança e abstração

#### S06.8.1 Chamadas comuns e estáticas

Método de instância recebe referência controlada ao objeto atual como receptor implícito interno, sem parâmetro adicional escrito. A assinatura de usuário tem parâmetros/resultados e genéricos conforme DEC-71–85. Locais/parâmetros conservam semântica por valor e novo frame a cada chamada. Estado do receptor é lido/modificado mediante seleção explícita de campos; não há qualificador const de método nem imutabilidade de referência por omitir mutabilidade (constante continua expressão de compilação). Chamadas são bem formadas apenas sob receptor, assinatura, tipo e visibilidade resolvidos. Tipo estático não muda após teste ou chamar método.

Método estático usa Classe.método(args), sem este/ancestral e sem lookup de membros de instância. Pode levar referências como parâmetros ordinários. Não criar estado global mutável associado à classe; constantes de classe são os únicos campos de classe estáticos de 1.0. Pode definir método de fábrica ordinário por chamada explícita de construtor. Métodos herdados não estáticos são acessíveis via receptor de classe derivada, observada visibilidade. Não resolver método estático via objeto ou nome da classe derivada quando pertence a outro tipo.

Avaliar receptor de chamada de instância uma vez, antes dos argumentos; manter identidade/vida até terminar chamada ou falha. Avaliar argumentos em ordem, uma vez e com conversões selecionadas como DEC-75. Reatribuição de um vínculo que forneceu receptor não faz a chamada atuar em objeto diferente; a referência já capturada determina identidade. Alterações válidas em objeto durante avaliação de argumentos são observáveis pelo corpo. Se avaliação de receptor/argumento falhar, não iniciar corpo. Sobrecarga é escolha estática, não avaliação especulativa de método. Retornos/escopos/cobertura e resultado vazio seguem DEC-76–77. Resolver retornos antes de descartar locais, garantias de vida a completar em 08.

#### S06.8.2 Hierarquia nominal e slots de despacho

Herança entre classes é simples: uma única classe base nominal totalmente resolvida (possível tipo genérico aplicado), nunca interface, registro, escalar ou parâmetro genérico isolado. Interface só herda interfaces, lista múltipla. Classe implementa lista de interfaces nominais; não repetir identidade direta (inclusive coincidência após substituição) nem permitir base/implementação de categoria incorreta. Repetir uma interface já herdada indiretamente é redundância permitida se não contradiz a identidade/requisitos; união por identidade canônica evita duplicar obrigação. Rejeitar ciclos de dependência de herança/implementação no nível de declaração, mesmo sem uso e ainda que mudem parâmetros genéricos. Separar esse grafo de dependências de campos/tipos (ciclos de tamanho, vida e expansão têm regras próprias).

Métodos de instância podem ter as seguintes categorias (um modificador no máximo pela EBNF):

- função normal: corpo concreto, ligação direta de acordo com a assinatura estática. Não criar slot virtual implícito só por pertencer a classe.
- virtual função: declara novo slot com assinatura de método e resultado fixados; visibilidade público/protegido; corpo concreto.
- sobrescrever função: fornece corpo concreto para slot virtual/abstrato herdado de mesma assinatura canônica; mantém slot e é virtual para descendentes.
- abstrata função: introduz slot sem corpo, público/protegido, somente em classe marcada abstrata. Se assinatura colide com slot herdado não usar mecanismo de reabstração; exigir sobrescrever com corpo ou deixar herdado.

Chave de assinatura de método: identidade do grupo por nome no tipo, aridade dos genéricos próprios e sequência canônica dos tipos de parâmetros, com equivalência alfa de DEC-78. Especialização de parâmetros da classe antecede comparação de chaves. Sobrecarga não se diferencia por resultado/nome de parâmetro/limite; para sobrescrever exigir que a chave exista no grupo de instância da vista base, tenha slot virtual/abstrato e mesmo tipo de resultado canônico e mesma visibilidade. Não aceitar override covariante de resultado nesta versão, redefinição de método normal herdado, categoria estática como override, ocultação de slot, reabstração, novo slot de mesma assinatura ou diferença de parâmetros por conversão. Não exigir comparação de corpo do método para selecionar slot; corpo e retorno são verificados separadamente. Uma classe pode acrescentar sobrecarga de parâmetro distinto a grupo de instância herdado não privado com mesma visibilidade, nunca ocultar grupo/assinatura original. Se duas assinaturas antes distintas coincidem depois de especialização, rejeitar aquela especialização; não escolher uma de forma dependente da origem.

Métodos de despacho dinâmico não têm parâmetros genéricos próprios na 1.0 (classe/interface parametrizada é permitida; seção 11). Método comum ou estático pode ter. Privado não declara virtual/abstrato/sobrescrever; são contratos abertos a descendentes. Visibilidade uniforme de grupo DEC-79 se aplica aos grupos de métodos (público, protegido ou privado) e à cadeia de herança de sobrecargas; não misturar categorias estático/instância de mesmo nome. Não há método que modifique a própria tabela de despacho em execução.

~~~tata
classe Animal:
    público virtual função falar() -> texto:
        retornar "Som de animal"

classe Cachorro herda Animal:
    público sobrescrever função falar() -> texto:
        retornar "Au au!"

classe Gato herda Animal:
    público sobrescrever função falar() -> texto:
        retornar "Miau!"

animais: lista[Animal] = [
    Cachorro(),
    Gato()
]

para animal em animais:
    mostrar(animal.falar())
~~~

Saída lógica Au au! e Miau!, cada um em sua linha. A lista foi explicitamente tipada: a Tatá não infere hierarquia comum de uma lista heterogênea de classes. Seleção de assinatura por Animal é estática; execução escolhe o corpo do slot da classe concreta retida em cada referência.

#### S06.8.3 Despacho e acesso

Tabela lógica de classe concreta inclui campos por identidade declarada, grupos de métodos disponíveis pela vista estática, slots de despacho herdados/substituídos e mapeamento de interfaces. Slot se identifica pela primeira declaração canônica virtual/abstrata em sua cadeia e assinatura concreta, não pelo índice físico de memória. A posição/representação física será escolhida posteriormente. A substituição do slot mais derivada é instalada para toda vista base desse objeto. Sobrecarga acrescentada em classe derivada não muda resolução de chamada cujo receptor estático é base. Método normal herdado conserva corpo selecionado estaticamente. Pela interface, regra da seção 9. ancestral.f(...) ignora despacho daquele slot, selecionando corpo concreto na vista base.

Resolver grupo de acordo com receptor estático e categoria (estático versus instância); não consultar classe dinâmica para coletar candidatas. Se o grupo é totalmente inacessível, emitir erro de acesso. Quando há membro potencialmente acessível, resolver a sobrecarga sobre todas as assinaturas do grupo (mesmo as protegidas de outra classe dona) e verificar acesso à declaração escolhida; nunca substituir melhor assinatura por candidata inferior por diferença de proprietário/acesso. Para construção e método estático de classe genérica, o tipo concreto necessário ao acesso é obtido pela seleção e verificado antes de execução. Inacessibilidade/ambiguidade é erro, não fallback. Visibilidade do corpo virtual selecionado é preservada pelo contrato de slot; chamada pública pela interface é autorizada pelo requisito estático, não depende de o chamador poder nomear classe concreta privada.

O compilador pode substituir despacho por chamada direta quando provar o corpo correto para todos os objetos alcançáveis, preservando avaliação de receptor/argumentos, identidade, visibilidade, falhas e verificações (DEC-09/50/70/94). Não afirmar antecipadamente eliminação universal de custo.

#### S06.8.4 Classes abstratas

Classe declarada abstrata não admite construção direta, mesmo que forneça corpos concretos para todos os métodos. Pode ter campos, padrões, construtores, métodos estáticos, normais, virtuais e abstratos. Subparte de base abstrata é inicializada normalmente por construção derivada. Classe não marcada abstrata deve possuir implementação concreta para todo slot abstrato herdado/introduzido e atender a todas as interfaces. Não converter automaticamente classe com métodos faltantes em abstrata: exigir declaração explícita. Não instanciar classe abstrata por referência de interface ou cast.

~~~tata
abstrata classe Forma:
    público abstrata função área() -> decimal

classe Quadrado herda Forma:
    privado lado: decimal

    público construtor(lado: decimal):
        este.lado = lado

    público sobrescrever função área() -> decimal:
        retornar este.lado * este.lado

forma = Quadrado(5.0)
mostrar(forma.área())
~~~

O construtor zero-argumento sintetizado de Forma participa da cadeia, embora Forma() seja ilegal. Saída 25.0 pelo formato decimal da Etapa 03. Não prometer cálculo geométrico em decimal de base 10 exato; valores decimais mantêm representação/checagens normativas.

### S06.9. Interfaces e conformidade nominal

Uma interface possui zero ou mais assinaturas de métodos públicos de instância sem corpo, tipos de parâmetros/resultados explícitos (resultado vazio pode ser omitido). passar permite interface marcadora vazia. Não há campos, constantes estáticas, construtores, corpos padrão, visibilidade de requisito alternativa, métodos virtual próprios com corpo ou método genérico próprio dentro de interface em 1.0. Uma interface pode ser genérica e herdar múltiplas interfaces nominais. Um valor de interface é visão de objeto já construído e não uma instância adicional ou cópia clônica. Não há conversão estrutural/duck typing; o tipo concreto precisa declarar/herdar a relação nominal de implementação.

~~~tata
interface Pagável:
    função calcular_total() -> inteiro64

classe Produto implementa Pagável:
    privado preço: inteiro64
    privado quantidade: inteiro

    público construtor(preço: inteiro64, quantidade: inteiro):
        este.preço = preço
        este.quantidade = quantidade

    público função calcular_total() -> inteiro64:
        retornar este.preço * inteiro64(este.quantidade)

produto: Pagável = Produto(1500, 3)
mostrar(produto.calcular_total())
~~~

#### S06.9.1 Composição de requisitos

Coletar requisitos de todas as interfaces ancestrais por identidade concreta e chave de assinatura. Mesma chave e mesmo resultado canônico provenientes de uma ou mais origens equivalem a uma obrigação da vista (união sem duplicar). Redeclaração própria exata de requisito herdado é permitida, redundante; duas assinaturas próprias com mesma chave são erro. Se duas origens têm mesma chave e resultados diferentes, rejeitar contrato composto ou classe que tenta implementá-las, não escolher pelo resultado. Sobrecargas de chave distinta convivem. Verificar ciclos antes de formar o conjunto de requisitos; ordem de interfaces declaradas não decide conflito nem método.

~~~tata
interface Identificável:
    função identificador() -> inteiro

interface Auditável herda Identificável:
    passar

interface Localizável herda Identificável:
    passar

interface Catalogável herda Auditável, Localizável:
    passar

classe Marca implementa Catalogável:
    público função identificador() -> inteiro:
        retornar 7

marca: Identificável = Marca()
mostrar(marca.identificador())
~~~

Identificável é uma obrigação lógica herdada pelas duas rotas. Não criar duas identidades de objeto nem exigir dois métodos duplicados.

#### S06.9.2 Implementação e chamada

Cada classe que declara uma interface ou a herda via base deve oferecer, no grupo de instância de classe, método público com chave e retorno **exatos** para cada requisito da união. Pode ser normal, virtual, sobrescrever, ou abstrato quando classe marcada abstrata. Não exigir modificador virtual se método normal atende a requisito; mapa de interface pode apontar diretamente para corpo concreto normal. Um método genérico de usuário (parâmetros de tipo próprios) não serve como implementação de requisito concreto por inferir tipos na chamada. Não permitir método estático, privado/protegido ou conversão de resultado para preencher requisito. Uma função livre com nome igual tampouco implementa. Classe abstrata deve ao menos declarar/herdar assinatura pública correspondente (abstrata com slot ou concreta); não adicionamos método implícito inexistente ao grupo. Assim seus contratos continuam verificáveis por classe/interface mesmo antes de implementação final.

Todas as interfaces nominalmente alcançáveis da classe concreta recebem associação lógica requisito → método público concreto ou slot; em objeto publicável não pode haver associação a corpo abstrato. Métodos públicos herdados podem satisfazer interface declarada pela primeira vez em descendente. Em descendente, reconstituir mapa por tabela herdada/substituída; se associação era virtual, sobrescrita do slot se reflete em chamadas via interface. Não reimplementar por ocultação de método normal. Um método pode atender a múltiplos requisitos idênticos. Apontar para corpo pela regra de associação, não executar busca de nome em runtime.

Na chamada de método por interface F, escolher assinatura apenas entre requisitos visíveis de F (incluindo suas bases) por DEC-80/81, e usar o mapa da classe dinâmica para aquele F e chave. Não assumir acesso a todos os métodos/campos da classe concreta. Conversão de visão entre interface derivada e sua base conserva identidade e o mapa adequado. Classes que por coincidência têm mesmos métodos mas não declaram/ herdam relação não são subtipos dessa interface. Marcadores sem métodos ainda exigem relação nominal para servir como limites genéricos.

### S06.10. Subtipagem, integração de conversões e operações

#### S06.10.1 Relação nominal

Escrever A ≤ B para relação reflexiva/transitiva **somente entre tipos de referência classe/interface** bem formados. Geradores:
- identidade canônica;
- classe para sua classe base concreta;
- classe para interface declarada em implementa;
- interface para interface base declarada em herda.

Usar fecho transitivo, sem covariância de famílias genéricas. A ≤ B significa toda referência A válida pode produzir visão B do mesmo objeto; não autoriza acesso a campos invisíveis ou representação distinta por reinterpretar bytes. Uma relação requerida precisa ter sido validada (assinaturas, implementação, limites e hierarquia). Não tratar igualdade de estrutura como relação, registro como implementador, interface como subtipo implícito de classe, nem relação baseada em objetos existentes naquele build. Nenhum tipo raiz universal é inserido. A relação entre tipos parametrizados da mesma declaração é identidade de parâmetros, salvo relação por cabeçalhos nominais distintos expressamente resolvidos (não derivar de subtipagem dos argumentos). Exemplo: Caixa[Cachorro] não converte implicitamente para Caixa[Animal].

A conversão base segura de Etapa 03/05 passa a incluir adicionalmente a subida nominal acima. Identidade + matriz numérica original mantidas. Aplicar à atribuição, passagem, retorno, inicialização de campo, literal contextual e outras posições DEC-41 e DEC-75. Injeção em opcional[B] admite uma subida A ≤ B antes de uma única injeção (DEC-43); não converter opcional[A] para opcional[B], lista[A] para lista[B], tupla/registro/dicionário já tipado para outra parametrização, nem desempacotar opção. Não admitir boxing automático de valores simples em interface. A nova categoria de adaptação preserva identidade, não cria objeto. Checar acesso aos tipos de destino em seus respectivos escopos.

#### S06.10.2 Conversão nominal verificada de visão

A descida/crosscast permitida da família de referência é uma extensão explícita de tentar_converter::[Destino](origem), introduzida nesta etapa **além** dos pares escalares de DEC-42. Destino deve ser tipo nominal classe/interface concreto quanto a seus parâmetros (classe pode ser abstrata como visão); origem é referência já válida de classe/interface. Avaliar origem uma vez, obter a classe dinâmica final do objeto, consultar sua relação válida com Destino. Se satisfaz, produzir opcional[Destino] presente com mesma identidade; senão ausente. Não construir objeto, chamar construtor, copiar campos, propagar tipo indefinido ou modificar o objeto/tipo do vínculo. Se avaliação da origem, obtenção de recurso ou operação independente falhar, não transformar tal falha em ausência: ausência significa somente incompatibilidade nominal. Pares de referências sabidamente disjuntos podem receber aviso; compatibilidade continua teste bem definido. Não aceitar origem opcional diretamente (usar acesso verificado), nem tentar_converter entre referência e escalar/composto. Aproximar/truncar/operadores numéricos mantêm seu domínio. Classe(ref) conserva significado exclusivamente de construção e seleção de construtor.

~~~tata
classe Animal:
    passar

classe Gato herda Animal:
    público função miar() -> texto:
        retornar "Miau"

animal: Animal = Gato()
talvez = tentar_converter::[Gato](animal)

se tem_valor(talvez):
    gato = obter_valor(talvez)
    mostrar(gato.miar())
    mostrar(gato == animal)
~~~

Saída esperada Miau e verdadeiro. Não há cast não verificado nem mudança automática do tipo estático da expressão animal em um ramo. A verificação de opcional na leitura conforme DEC-43 continua.

#### S06.10.3 Compatibilidade em sobrecargas e inferência

Estender função base de adaptação/conversão exata de DEC-80/81 para relação nominal, sem alterar ranking (I,G,B) anterior. G=0 identidade canônica; G=1 subida nominal segura ou conversão base exata prévia; G=2 outra materialização contextual permitida. A comparação de destinos de mesmo I/G com G=1 usa conversibilidade base (incluindo a nominal). Preferir destino estritamente mais específico que converte para outro e não vice-versa. Se incomparáveis (por exemplo duas interfaces independentes que objeto implementa), não eleger por ordem textual, distância de herança, "classe antes de interface" ou tipo dinâmico. Vetores de qualidade e empate concreta/genérica seguem DEC-81. Compatibilidade de retorno não desempata. Mesma função livre, método e construtor seguem plano de argumentos; receptor é resolvido separadamente, antes de escolher grupo, não conta como argumento extra para pontuar candidatos. Selecionar assinatura tem base só no tipo estático dos argumentos.

~~~tata
interface Nomeável:
    função nome() -> texto

classe Animal implementa Nomeável:
    público função nome() -> texto:
        retornar "Animal"

classe Gato herda Animal:
    passar

função identificar(x: Nomeável) -> texto:
    retornar "interface"

função identificar(x: Animal) -> texto:
    retornar "classe"

g = Gato()
mostrar(identificar(g))
v: Nomeável = g
mostrar(identificar(v))
~~~

Saída classe e interface. Animal é mais específico que Nomeável pela relação nominal; depois de converter para visão estática Nomeável, a outra assinatura não é aplicável implicitamente. Não selecionar pelo corpo dinâmico.

Inferência autônoma de coleções DEC-45 permanece: mesmos tipos canônicos ou união numérica anterior, sem procurar superclasse/interface comum. Usar contexto anotado de coleção e materializar elementos com adaptação nominal válida; lista[Animal] literal pode receber Gato e Cachorro, mas lista[Gato] já tipada não se converte para lista[Animal]. Inferência genérica DEC-83 usa evidências rígidas/flexíveis, pareamento de construtor/identidade e única injeção na raiz; **não** percorrer ancestrais de A para deduzir T de padrão Interface[T]. Fornecer argumentos explícitos ou antes obter visão de interface tipada. Dois tipos rígidos de referência distintos para o mesmo T não são unidos; o autor pode explicitar a base/interface que ambos satisfazem. Essas restrições evitam resolver T por busca em interfaces múltiplas.

#### S06.10.4 Igualdade, constantes e impressão

- Comparação direta de **dois operandos referência nominal não opcionais**: == verdadeiro somente se compartilham identidade de objeto, mesmo se seus tipos estáticos são diferentes (inclui duas vistas de interfaces não relacionadas); != negado. Não comparar campos, executar métodos do usuário, usar endereço de armazenamento ou conteúdo. Objetos de classes sem qualquer identidade comum simplesmente não serão iguais; não fornecer ordenação de objetos.
- Não misturar referência com número/texto/registro na comparação. Opcional continua opção (mesmo tipo canônico para igualdade de duas opções; ausência literal testa etiqueta), sem desempacotar automaticamente. DEC-46 dos compostos se mantém e referências contidas comparam identidade nos respectivos componentes; não seguir ciclos de objeto recursivamente.
- Chaves de dicionário permanecem as de DEC-45; sem classe/interface, hash de identidade público ou igualdade personalizada nesta revisão. Tipo de constante e valores de caso/escolher continuam DEC-40/68: referência e composto que contém tipo de referência não são tipos constantes admitidos. Não introduzir referência imortal por constante de objeto.
- Mostrar/escrever não tornam referências classe/interface formatáveis automaticamente (nem compostos cujos tipos contenham referência não formatável, mesmo opção ausente). O autor pode selecionar campo textual permitido ou chamar explicitamente método que retorna valor formatável, por exemplo mostrar(objeto.descrever()). Nenhuma reflexão/serialização arbitrária, impressão de endereço, chamada implícita de método ou exposição de campos privados. DEC-52–53 preservados.

### S06.11. Classes, interfaces e métodos genéricos

#### S06.11.1 Famílias nominais e instâncias

~~~tata
classe Caixa[T]:
    privado conteúdo: T

    público construtor(valor: T):
        este.conteúdo = valor

    público função obter() -> T:
        retornar este.conteúdo

caixa = Caixa("Tatá")
numero = Caixa(10)

mostrar(caixa.obter())
mostrar(numero.obter())
~~~

A chamada Caixa(...) infere somente pelos parâmetros de **construtor candidato**, com procedimento DEC-83; Caixa::[T](...) fornece todos os parâmetros de classe explicitamente, sem genéricos próprios de construtor. Anotação usa Caixa[T] em posição de tipo. Não usar Caixa[T](...) (colchete em expressão é índice). A construção recebe tipo nominal concreto escolhido, não inferido do destino do vínculo. Se construtor zero-argumento ou parâmetros não dão evidência de todo T, exigir argumento explícito. A seleção de assinatura não usa validade de corpo como filtro para fallback; após seleção verificar a especialização completa de classe/construtor, inclusive duplicatas, herança, padrões, tipos, contratos de acesso, binds e corpo.

Classe/interface genérica possui parâmetros concretos armazenáveis, limites nominais e regras de declaração DEC-82–85. Cabeçalhos herda/implementa podem referir parâmetros do tipo em tipos nominais parametrizados (não herdar parâmetro de tipo isolado). Substituir parâmetros em base, interface, campo, assinatura e limites; validar categorias, conformidade exata e todas obrigações da instância. Interface pode descrever método com tipo T em parâmetro/resultados. Não inferir T de receptor dinâmico nem reinterpretar parametrização.

~~~tata
interface Fonte[T]:
    função obter() -> T

classe Depósito[T] implementa Fonte[T]:
    privado valor: T

    público construtor(valor: T):
        este.valor = valor

    público função obter() -> T:
        retornar este.valor

fonte: Fonte[inteiro] = Depósito(15)
mostrar(fonte.obter())
~~~

Interface Fonte[inteiro32] é identidade distinta de Fonte[inteiro64]. Declarações diferentes que por substituição passam a exigir mesma chave e resultados incompatíveis são rejeitadas. Uma classe pode implementar duas parametrizações da mesma interface em ramos nominais independentes se todos requisitos unificados forem compatíveis; isto não cria covariância. Grafo de expansão DEC-87 ainda impede caminho de uma especialização de declaração a outra diferente da mesma, mesmo por campo/assinatura/instância de tipo criada na análise. Dois tipos distintos da mesma declaração em ramos independentes são normais. Não confundir grafo de herança sem ciclos com referência lógica cíclica de campos.

#### S06.11.2 Limite genérico de interface

DECs 84–85 passam a usar relação nominal definida em 10.1: T satisfaz I se T ≤ I. Forma de limite nominal, argumentos de parâmetros anteriores e rejeição de autorreferência mantidos. Se T é classe, não boxing; se T é interface apropriada, valor já é visão de referência e chamada pode exigir despacho. Um registro ou escalar com método coincidente não satisfaz limite, nem tipo sem relação declarada. A instanciação verifica todo corpo após substituição, no contexto de definição. Sobrecarga considera limites antes da classificação, e erro do corpo vencedor não permite seleção inferior. Membros exigidos pelo limite estão disponíveis em especialização válida. Não prometer prova simbólica completa das obrigações não dependentes somente por modelo do kit.

~~~tata
interface Exibível:
    função descrever() -> texto

classe Livro implementa Exibível:
    público função descrever() -> texto:
        retornar "Livro Tatá"

função imprimir[T: Exibível](dado: T):
    mostrar(dado.descrever())

imprimir(Livro())
~~~

#### S06.11.3 Genéricos de método e estáticos

Método normal de instância e método estático podem declarar parâmetros genéricos próprios. Não repetir nome de parâmetro de tipo da classe, nem protegidos; limites podem consultar parâmetros externos de classe e parâmetros próprios anteriores. Para receptor de instância C[A,...], parâmetros de classe já fixos pela visão estática; Método::[U,...](...) qualificado pelo objeto fornece apenas argumentos próprios. Instâncias de método identificadas por declaração + classe concreta de definição + argumentos próprios, com reutilização canônica (DEC-86). Para métodos virtuais/abstratos/sobrescrever e requisitos da interface, proibir lista genérica própria; seus tipos podem conter parâmetros da classe/interface, resolvidos antes de formar slot. Restrição evita necessidade de estratégia de despacho dinâmico sobre conjunto aberto de argumentos de tipo, tabelas dependentes de uso ou boxing obrigatório nesta 1.0; gramática aceita forma, análise semântica rejeita. Não proibir genericidade de classe ou interface.

Em acesso a método estático de classe genérica, Classe.método(...) tem candidatos próprios da declaração (sem herança de estáticos). Os parâmetros de tipo disponíveis à inferência são os da classe **seguidos** dos parâmetros do método na ordem declarada. Explicitamente Classe.método::[A,...,U,...](...) fornece todos nessa ordem; não resolver tipos pelo retorno nem usar Classe[A] em posição de expressão. Não precisa de receptor ou criar instância de classe. A classe concreta selecionada e método são validados sem inicialização de objeto; para constante Classe.CONST independente de parâmetros não inferir tipos de classe. Método estático que não usa T em seus parâmetros ainda requer tipo explícito se T não puder ser inferido; não usar parâmetro genérico default oculto.

~~~tata
classe Fábrica[T]:
    público estática função juntar[U](a: T, b: U) -> tupla[T, U]:
        retornar (a, b)

mostrar(Fábrica.juntar(7, "Tatá"))
mostrar(Fábrica.juntar::[inteiro64, texto](10, "Oi"))
~~~

~~~tata
classe Conversor[T]:
    privado original: T

    público construtor(valor: T):
        este.original = valor

    público função par[U](outro: U) -> tupla[T, U]:
        retornar (este.original, outro)

c = Conversor(3)
mostrar(c.par("Ana"))
mostrar(c.par::[texto]("Bia"))
~~~

### S06.12. Composição, referências e lugares estáveis

Composição é armazenamento de valor ou referência controlada em campo. Um campo de registro contém valor segundo DEC-47; campo de classe/interface contém referência válida, podendo referir objeto fornecido externamente ou criado no corpo. Não converter composição em herança, clonar implicitamente subobjeto, criar novo escopo de tipo ou sugerir que o objeto contém ponteiro cru. Métodos podem delegar operações a outros objetos por chamada ordinária, preservando encapsulamento. Criar objeto interno no construtor ou receber referência por parâmetro é escolha explícita; cópia de referência implica compartilhamento de identidade. Regras de recursos exclusivos e relação de duração/posse são Etapa 08. Recomendar composição quando apenas se deseja reutilizar outra operação, sem declarar relação de subtipo.

~~~tata
classe Motor:
    público função ligar() -> texto:
        retornar "Motor ligado"

classe Carro:
    privado motor: Motor

    público construtor(motor: Motor):
        este.motor = motor

    público função ligar() -> texto:
        retornar este.motor.ligar()

carro = Carro(Motor())
mostrar(carro.ligar())
~~~

Exemplo de objeto completamente inicializado antes de ser fornecido a outro construtor. Nenhum construtor usa receptor pendente como valor.

#### S06.12.1 Atualização de campo e estabilidade

Estender DEC-60 à identidade lógica de lugares com referências. Um campo de objeto tem lugar identificado por (identidade do objeto, identidade declarada do campo), independentemente da visão, grafia de variável ou endereço físico atual. Para membro/índice sob valor composto armazenado em campo, registrar caminho de sublugares e ancestrais pertinentes. Ao atravessar referência válida para outro objeto, usar a identidade do objeto obtida como nova raiz, com garantia de vida; não guardar ponteiro cru e não reavaliar expressão receptora. Durante resolução de seletores de valor, proteger os ancestrais pertinentes antes de avaliar efeitos que possam invalidá-los. Manter segurado o objeto capturado até finalizar uso; reatribuição de vínculo de referência que não faz parte de lugar reservado/ancestral pertinente não muda o destino já resolvido. A reserva da identidade de campo não bloqueia automaticamente todos os outros campos do objeto.

Atribuição simples/composta a campo resolve e valida lugar mutável uma vez e o estabiliza; composto lê valor anterior válido; avalia RHS e conversão/resultado em ordem, somente efetiva depois de sucesso. A tentativa por outro alias de substituir lugar reservado ou invalidar sublugar/ancestral protegido falha F0407 antes da mutação; leituras e alterações de lugares lógicos distintos continuam permitidas. Métodos que modificam campos cumprem mesmas regras, não há acesso clandestino por este ou por interface. A reserva é conceito semântico (não implementação de lock obrigatório) e precisa encerrar em sucesso/falha/retorno. Uso estaticamente inválido rejeitado; se risco dinâmico não demonstrado ausente, inserir guarda. No perfil seguro não aceitar memória pendente, acesso fora do tempo de vida ou duplicação de recurso para acelerar cópia.

~~~tata
classe Estoque:
    público quantidade: inteiro = 0

s = Estoque()
alias = s
alias.quantidade = 5
mostrar(s.quantidade)
mostrar(s == alias)
~~~

Este caso mostra alias válido. Um acesso concorrente à reserva dentro de efeito durante RHS, quando existir, será checado segundo DEC-60/F0407. Não há concorrência de usuário nesta versão (DEC-13).

#### S06.12.2 Coleções de referências, ciclos e segurança

Cópias lógicas de listas/registros de referências não alteram a lista/registro original ao trocar elemento/campo de referência, mas preservam identidade e estado dos objetos apontados. para mantém snapshot lógico da sequência/pares conforme DEC-67 (se itens são referências, snapshot guarda quais objetos, não clone de seus campos). Mudanças observáveis dos campos desses mesmos objetos permanecem visíveis; substituição de item na coleção fonte não muda sequência snapshot. Texto/coleções imutáveis e representação de registro continuam conforme DEC-35/45–48. Referência nominal quebra dependência de tamanho inline: registro pode conter referência de classe, classe pode conter registro por valor, desde que grafo de layouts inline de valores finito e expansão de tipos DEC-87 válida.

~~~tata
classe Nó:
    privado próximo: opcional[Nó] = ausente

    público função ligar(outro: Nó):
        este.próximo = outro

a = Nó()
b = Nó()
a.ligar(b)
b.ligar(a)
~~~

O exemplo descreve grafo lógico cíclico **depois** de objetos completos. Não autoriza publicação de pendente ou ciclo de tamanho inline, nem é prova de recuperação de memória. O mecanismo capaz de tratar ciclos e objetos compartilhados sem vazamento não aceitável, acesso inválido ou dupla liberação é uma pendência explícita de 08. Não fixar ARC/GC/arena, campos fracos ou política de coleta agora; se a implementação exigir restrições adicionais ao contrato, registrar mudança e justificativa, nunca alterar sem aviso. Segurança de objeto requer correção do frontend, IR, runtime, biblioteca e fronteiras auditadas; não se obtém apenas por usar sintaxe de classes.

### S06.13. Integração modular — API com interface e implementação privada

Arquivo contadores.tata (módulo importado):

~~~tata
módulo contadores

público interface Consultável:
    função consultar() -> inteiro

privado classe Contador implementa Consultável:
    privado valor: inteiro

    público construtor(valor: inteiro):
        este.valor = valor

    público função consultar() -> inteiro:
        retornar este.valor

público função criar(valor: inteiro) -> Consultável:
    retornar Contador(valor)
~~~

Arquivo principal.tata:

~~~tata
importar contadores como cont

item = cont.criar(30)
mostrar(item.consultar())
~~~

O tipo estático de item é a interface pública Consultável, definida no módulo contadores; não é o tipo privado Contador. Sua classe concreta permanece interna ao módulo. Consumidor pode chamar contrato público, não acessar Contador diretamente nem campo privado. Saída lógica prevista 30. Nenhum módulo executa construção de topo durante importação (DEC-92); instância nasce na chamada criar. Se usuário não precisa de OO, as funções livres dos estágios anteriores permanecem suficientes.

### S06.14. Projeção para Tatá IR e metas de implementação

A análise semântica de 06 estende a única Tatá IR tipada (DEC-06/09/94). Coletar declarações e módulos; resolver tipos nominais, limites, relações e grafos; validar grupos de membros, visibilidade, contratos/interfaces, assinaturas/slots e instâncias; validar construtores, cobertura e init; baixar chamadas/seletores/projeções/referências, preservar avaliação e falhas, depois analisar propriedade/layout (08) e otimização/backend. No frontend as seguintes operações conceituais precisam estar distinguíveis:

| Operação | Evidência a carregar na IR |
|---|---|
| construção | assinatura selecionada, identidade pendente nova, ordem de argumentos e base/defaults, máscaras de inicialização, sucesso/publicação ou falha e limpeza |
| leitura/escrita de campo | declaração/tipo do campo, receptor lógico, vida, lugar/ancestrais, guarda de acesso/estabilidade, conversões |
| chamada direta | alvo método selecionado e tipo estático; argumentos/materialização/transferências |
| chamada virtual | slot canônico da vista estática, assinatura, receptor válido, possibilidade de despacho direto provado |
| chamada de interface | identidade concreta de interface e requisito, associação semântica a método/slot e receptor |
| ancestral.método | chamada direta do corpo base no mesmo objeto |
| adaptação nominal | prova estática de relação ou teste dinâmico de tipo com resultado opcional; mesma identidade |
| igualdade de referência | operação de identidade lógica, não leitura arbitrária de memória |
| genérico | identidade de declaração, parâmetros concretos, obrigações verificadas, chave de instância reutilizada |

A IR pode usar tabelas de despacho, identificador de tipo e ponteiros controlados internos, thunks de adaptação ou representações equivalentes; não congelar vtable/ABI, largura de handle, cabeçalho, contador de referência ou layout de objetos antes de etapa 08. O custo de abstração deve ser medido (MET-01–11), com benchmarks posteriores separando construção/alocação, atualização de campos, despacho virtual/interface, chamada direta, agregados de valor/refs, retenção e ciclos. Não introduzir reflexão ampla ou máquina virtual obrigatória só por usar classes. Quando prova permitir, desvirtualizar, inline, eliminar alocação/retenção não observável; sem prova manter verificações e contrato. Não sacrificar segurança ou alterar resultado de seleção por perfil otimizado. O projeto continua modular, nativo/offline e procedural sem classes.

Futuro detalhar e inspeção (07) poderão tornar visíveis inserção de base implícita, inicialização de campos, razões de sobrecarga, conversões de visão, slot, reservas e decisões de layout/propriedade. Não definir opções específicas, habilitar ponteiros crus, liberação insegura ou aceitar objeto incompleto sob detalhamento.

### S06.15. Diagnósticos de orientação a objetos

Códigos novos, preservando famílias anteriores:

| Código | Condição principal |
|---|---|
| TATA-E0601 | Tipo nominal/categoria de base ou interface inválidos, identidade repetida ou ciclo de herança |
| TATA-E0602 | Campo/constante/membro inválido, nome duplicado/ocultação por campo, inicializador proibido |
| TATA-E0603 | Assinatura/grupo de membros ou construtores duplicado/incompatível, visibilidade/categoria divergente, ocultação |
| TATA-E0604 | Receptor/seleção este/ancestral/categoria de membro inválidos |
| TATA-E0605 | Membro ou construtor inacessível |
| TATA-E0606 | Slot/sobrescrever inválido, virtual privado, chamada direta de ancestral abstrato |
| TATA-E0607 | Classe abstrata/não construível ou slot abstrato sem implementação em classe concreta |
| TATA-E0608 | Contrato/conformidade de interface incompatível, ausente ou conflitante |
| TATA-E0609 | Forma/encadeamento de construtor inválidos (inclui ancestral implícito sem base acessível) |
| TATA-E0610 | Leitura de campo não definido ou saída normal com campo não inicializado |
| TATA-E0611 | Uso como valor, publicação ou despacho em receptor pendente de construção |
| TATA-E0612 | Parâmetro/limite genérico de OO inválido, incluindo genéricos próprios em slots/requisitos dinâmicos |

Usar E0505/E0507 para ausência de candidato/ambiguidade de chamada (inclui construtor e ancestral explícito), E0506 para argumento de tipo concreto/limite não satisfeito, E0511 para exposição de tipo privado, E0512 para expansão polimórfica, E0301–0310 para valores/conversões/constantes/coleções/registro, E0402 para formatação incompatível, E0406–08 para destinos de controle inválidos conforme contexto e F0407 para mutação dinâmica conflitante de lugar. Retornar expressão em construtor é E0609; retornar fora da função/construtor continua E0408. Ordem de diagnóstico quando múltiplas violações, conjunto de testes de conformidade e formato canônico de mensagens serão consolidados em 10. Exaustão de recursos, propagar falha e limpezas nativas permanecem em 08. Não recomendar cast não verificado, inicialização de memória crua, desativar checagem ou mudar visibilidade automaticamente como solução.


---

## S07 — Detalhamento progressivo e inspeção

**Origem:** Tata_Etapa_07_Detalhamento_Progressivo_v0.7.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S07.1. Escopo, precedência normativa e continuidade

Este documento ativa semanticamente o comando `detalhar` previsto nas Etapas 01–02. Define o registro fechado de opções da primeira versão, resolução de políticas, regras estáticas, contratos de implementação, relação entre modos automáticos/explicitados e a inspeção de compilação. As exigências de desempenho continuam metas mensuráveis da Etapa 01, não resultados de medição.

São preservados TATA-SPEC-01–06, TATA-GRAM-02 v0.2.0 (81 produções EBNF e 43 palavras reservadas ativas conforme a classificação original) e DEC-01–124. A entrada de um projeto continua escolhida pelo driver; a extensão é .tata, UTF-8, identificadores em NFC e XID com UCD 16.0.0, indentação e palavras reservadas já definidas. Arquitetura: frontend implementado em Rust, uma Tatá IR tipada, backend LLVM e vinculação LLD no alvo inicial; programas nativos não dependem do Python dos oráculos. Não há segundo compilador, interpretador, VM, modo inseguro, mudança de gramática, linguagem de macros, novo SDK obrigatório ou alteração da regra de módulos.

Neste documento definem-se políticas, não o algoritmo final de propriedade/vida, esquema de referências, alocador, ABI de objetos, tratamento nativo de falhas, concorrência nem estratégia de desempenho. A Etapa 08 deverá satisfazer estes contratos e demonstrar sua viabilidade; ausência de suporte ou prova a uma exigência estrita impede compilação. A Etapa 09 definirá empacotamento/driver, formatos de projeto, ferramentas e biblioteca; 10 consolidará conformidade. Nada aqui autoriza marcar uma decisão física pendente como realizada.

**Termos:** a política é uma instrução estática sobre elaboração ou planejamento; operação lógica é uma operação da semântica tipada; evento físico é uma obrigação de materialização, transferência, guarda ou transformação atribuída a uma operação. Certificado significa evidência gerada e verificada pelo compilador, não texto/assertiva fornecida pelo autor. As evidências dos oráculos deste pacote são fixtures de teste, não certificados obtidos de programas.

#### S07.1.1 Invariantes que nenhuma opção pode revogar

1. Tipos estáticos e valores/conversões das Etapas 03, 05 e 06. Um vínculo não muda de tipo ao ser reatribuído, e a representação não é um tipo nominal novo.
2. Aritmética inteira com overflow detectado, divisores/índices/domínio/precisão verificados; decimais finitos conforme RNE, zeros com sinal e demais regras existentes; nada de fast-math, truncamento escondido ou resultados indefinidos ao escolher desempenho.
3. Ausência é um valor de opcional, não endereço nulo desreferenciável nem regra universal para falhas. Nenhuma política cria ou remove um efeito de entrada/saída, muda a ordem observável de avaliação ou converte falha em sucesso fictício.
4. Sem leitura de armazenamento não inicializado, desalocação prematura/dupla, alias usado para invalidar lugar reservado, vazamento de receptor pendente, cast cru, bypass de encapsulamento ou escolha dinâmica de assinatura que não obedeça às regras anteriores.
5. Identidade de classes e interfaces, igualdade, cópia lógica de valores (inclusive componentes que são referências), inicialização e despacho preservados. As políticas não introduzem operação observável de consultar endereço, bytes de preenchimento ou contagem de referências.
6. Erro de fonte continua erro mesmo em trecho inalcançável. Falhas em execução ocorrem conforme alcançabilidade e regras anteriores. Prova de que um caminho não é executado pode remover seu código físico, nunca perdoar violação estática.
7. Mudanças explícitas de tipo podem mudar legitimamente a operação (por exemplo, a largura de cálculo); escolhas físicas só são admissíveis quando mantêm as operações e efeitos do programa tipado. Otimização nunca é permissão de diminuir segurança.

### S07.2. Sintaxe — a única forma de superfície

A gramática de 02 permanece exatamente a mesma:

~~~ebnf
detalhamento = "detalhar", "(", lista_opcoes, ")", ":", bloco ;
lista_opcoes = opcao_detalhe, [ ",", [ lista_opcoes ] ] ;
opcao_detalhe = caminho, "=", expressao ;
caminho = IDENTIFICADOR, { ".", IDENTIFICADOR } ;
~~~

Uma opção no AST passa por validação estática adicional (não é avaliação de expressão Tatá). A lista exige pelo menos uma opção e permite vírgula final. As quebras e comentários internos aos parênteses seguem 02; após dois-pontos, o bloco comum exige pelo menos uma instrução (`passar` para bloco sem ação). As chaves são caminhos pontuados comparados integralmente ao catálogo. Seus componentes e átomos não são palavras reservadas novas.

~~~tata
detalhar(memória.armazenamento = pilha, otimização = "velocidade"):
    quantidade = 10
    mostrar(quantidade)
~~~

~~~tata
detalhar(
    tipos.inteiro = inteiro64,
    tipos.decimal = decimal32,
    otimização = velocidade,
):
    quantidade = 1500
    taxa = 0.1
    mostrar(quantidade, taxa)
~~~

#### S07.2.1 Espaço de nomes das opções

No lado esquerdo de cada igual, o caminho representa somente a chave normativa; não se procura variável, membro, classe, módulo ou alias importado. No lado direito aceita-se exatamente um átomo identificador sem qualificação ou um único literal de TEXTO com valor decodificado igual a uma escolha válida do catálogo. O parser deve preservar a forma sintática o suficiente para distinguir esse caso de expressão agrupada, chamada ou acesso a membro. Um valor de caractere NÃO é texto.

Exemplos de escolhas equivalentes: `pilha` / `"pilha"`; `inteiro` / `inteiro32` na opção tipos.inteiro; `decimal` / `decimal64` em tipos.decimal. A checagem de identificadores é a de 02 (NFC obrigatório, sensível a caixa e acentos). Texto decodificado não é normalizado, não sofre trim, comparação aproximada nem tradução de inglês; escapes lícitos têm sua interpretação usual. Alias de tipo só no seletor numérico correspondente, de acordo com DEC-32; não se aceita nome de usuário com significado de política.

Isto mantém a forma documentada em 02 sem permitir código executável em configuração. Mesmo uma expressão constante como 1 + 1, um nome de constante de programa, chamada pura, valor booleano, acesso modo.pilha, literal numérico, concatenação de textos ou (pilha) não é forma de opção. A exceção é quando um nome simples coincide exatamente com o átomo do catálogo: nesse caso é o átomo, nunca uma leitura do vínculo homônimo. Não permitir variáveis de ambiente, relógio, argumentos de execução, opções construídas por expressão, I/O, função de usuário nem configuração recebida pela rede. Não avaliar nem inferir tipos ordinários do cabeçalho como código: nenhuma dessas construções produz um efeito.

~~~tata
pilha = "palavra de programa"
detalhar(memória.armazenamento = pilha):
    mostrar(pilha)
~~~

Neste exemplo o primeiro pilha de dentro do cabeçalho é o átomo de política. O pilha dentro de mostrar é lookup de nome comum, de tipo texto. O pedido de armazenamento não se aplica retroativamente ao vínculo externo.

#### S07.2.2 Locais permitidos

detalhar é instrucao_composta. Pode ocorrer como instrução executável na entrada do aplicativo e em blocos de instruções: função, método normal/estático/virtual/sobrescrito, construtor, condição, laço, caso ou outro detalhar. Não pode envolver declaração de função/tipo/módulo/importação, campo de classe ou registro, assinatura nem membro de interface. Arquivo importado não tem instrução executável de topo. Não introduzir um detalhar global ou bloco de declarações para contornar DEC-24/27/72/91.

O construtor mantém exigência de encadeamento ancestral no lugar especificado em 06; detalhar não permite esconder uma chamada ancestral que deveria ser a primeira instrução direta, nem modifica inicialização definida/embargo de este.

### S07.3. Catálogo fechado de v1.0

O termo automático é aceito em TODAS as chaves. Restaura o valor da raiz de compilação dessa chave, e não a configuração do pai imediato (seção 4). Não é opção para obter resultado sem verificação. Os aliases de inteiros/decimais listados em 2.1 são os únicos aliases do catálogo.

| Chave completa | Valores adicionais a automático | Padrão na raiz / finalidade | Natureza |
|---|---|---|---|
| tipos.inteiro | inteiro8, inteiro16, inteiro32, inteiro64, natural8, natural16, natural32, natural64 | DEC-33/37: inteiro32 se couber, senão inteiro64, senão erro | Elaboração estrita do literal autônomo |
| tipos.decimal | decimal32, decimal64 | decimal64 | Elaboração estrita do literal autônomo |
| tipos.inferência | explícita | inferência existente | Requisito estático |
| memória.armazenamento | pilha, dinâmica | planejamento seguro quando houver materialização | Exigência física condicional à materialização |
| memória.alocação | pilha, dinâmica | planejamento seguro do backing/instância | Exigência física condicional à materialização |
| memória.transferência | copiar, mover | cópia lógica e estratégia física legal | Exigência física de aquisição por valor |
| erros.tratamento | propagar, explícito | propagação normal das falhas definidas | Disciplina estática; não é interceptação |
| dados.representação | canônica, compacta | canônica para agregado materializado; otimizações legais sem observabilidade de bytes | Exigência de layout elegível |
| otimização | equilibrada, velocidade, tamanho, nenhuma | perfil raiz equilibrada na ausência de seleção de perfil | Preferência de objetivo; nenhuma é restrição estrita |
| otimização.verificações | manter, eliminar_com_prova | manter se não houver prova válida, eliminação legal caso haja | Restrição de guardas e requisito condicional |
| otimização.incorporação | preferir, exigir, evitar | seleção automática segura | preferir é preferência; exigir/evitar são estritas |

Todas as chaves são independentes mesmo se uma é prefixo textual de outra (otimização e otimização.verificações). Não aceitar uma chave como objeto de opções ou usar prefixo para atualizar subárvore. O catálogo tem 11 chaves, 30 valores específicos e 11 ocorrências de automático (41 pares chave/valor canônicos; os aliases não acrescentam escolhas semânticas).

**Estrita vs preferência.** Exigência estrita deve ser cumprida no evento aplicável, ou diagnosticada; falta de prova não autoriza fallback. Uma restrição condicional só exige o que sua condição prevê: eliminar_com_prova nunca exige inventar prova, mover não exige mudar a semântica da origem, e as opções físicas não exigem criar artificialmente armazenamento que a semântica não precisa materializar. Preferência pode não ser satisfeita quando segurança, correção, orçamento, disponibilidade do corpo ou alvo a impedirem; relatório identifica motivo. O requisito é respeitar a política e explicar a escolha, não prometer que a estratégia acelera o programa.

Não há opção de desligar verificações, obter ponteiro cru, forçar endereço/alinhamento incompatível, reinterpretar memória, mexer em lixo/padding, ignorar overflow, apagar erros, gerar objeto incompleto, alterar despacho, forçar escrita de campo privado, habilitar recursos linguísticos experimentais, alocar/desalocar manualmente, executar código em compilação ou mudar semântica de um tipo por perfil. Valores/chaves fora do catálogo são erros, inclusive grafias aproximadamente semelhantes.

### S07.4. Escopo léxico, aplicação e precedência

#### S07.4.1 Ambiente imutável

Seja P0 um mapa raiz total das 11 chaves. No perfil raiz, os controles não relacionados ao objetivo de otimização têm o valor automático; a escolha efetiva de otimização é definida pelo driver quando selecionar um perfil (equilibrada por omissão; pode ser velocidade, tamanho ou nenhuma). A definição não fixa ainda o formato de arquivo de projeto nem flags de seleção de perfil; desenvolvimento/lançamento não alteram regras de tipos, falhas nem segurança. A Etapa 09 define a interface do driver conforme este contrato. Não há opções globais de outro domínio escondidas em arquivo de ambiente.

Cada cabeçalho B recebe o mapa P do seu entorno léxico. Resolver seus pares em ambiente próprio (simultaneamente em relação a P). Para cada chave k:
- se não mencionada: P_B[k] = P[k];
- se mencionada com automático: P_B[k] = P0[k], registrando origem reset de B;
- se mencionada com escolha específica válida: P_B[k] = canon(escolha), registrando B.

Validar P_B inteiro antes do bloco. O mesmo k duas vezes no MESMO cabeçalho é erro mesmo com valores iguais/aliases. A aplicação não depende da ordem dos pares. Se o cabeçalho for inválido, não analisar seu corpo sob uma política inventada; continuar diagnóstico independente quando possível. A origem de uma opção herdada é o cabeçalho que a escolheu, não o filho que apenas a utilizou.

Quando o bloco acaba, retornar ao contexto lexical do pai (não escrever registros de política em execução). Irmãos não herdam decisões uns dos outros. Blocos comuns herdam o ambiente, inclusive por condição/iteração; não há consulta de condição de execução para resolver uma opção. Validar a opção e as operações da região mesmo que fluxo de controle torne sua execução impossível, observadas as regras separadas de falha dinâmica.

~~~tata
detalhar(tipos.inteiro = inteiro64):
    numero = 10
    detalhar(tipos.inteiro = inteiro8):
        pequeno = 20
        mostrar(pequeno)
    outro = 30
    detalhar(tipos.inteiro = automático):
        padrão_local = 40
        mostrar(padrão_local)
    mostrar(numero, outro)
normal = 50
mostrar(normal)
~~~

Tipos esperados: numero e outro inteiro64; pequeno inteiro8; padrão_local e normal inteiro32. pequeno/padrão_local não são visíveis depois do próprio bloco. A chave inteira restaurada no filho não muda a escolha de numero nem outro.

#### S07.4.2 Vínculos e destinos de controle

Escopo de nomes é o ordinário de DEC-39/61: declarar um novo vínculo dentro de detalhar não exporta o vínculo; atribuir a nome mutável visível o modifica, sem redeclarar nem trocar seu tipo. A forma variável permite o sombreamento conforme regras anteriores. Constantes, nomes predefinidos, funções e campos preservam sua resolução. detalhar não é função, laço, transação, catch ou objeto.

~~~tata
contador: inteiro = 0
repetir 3 vezes:
    detalhar(tipos.inteiro = inteiro64):
        contador += 1
        se contador == 2:
            continuar
        mostrar(contador)
~~~

A literal em contador += 1 obedece ao contexto do operando tipado. continuar destina-se ao laço mais próximo conforme DEC-63/66. parar, retornar e os caminhos de falha/limpeza atravessam o bloco e chegam aos destinos lexicais normais. Uma repetição da região executa instruções ordinárias com decisão já compilada, não reinterpreta o cabeçalho.

#### S07.4.3 Chamadas, módulos, classes e genéricos

Política tem origem na DEFINIÇÃO das operações, não pilha dinâmica de chamadas. O chamador pode modificar a materialização dos seus próprios literais, transferências de argumentos, criação de uma instância no site do construtor, guardas e estratégia da chamada. O corpo da rotina chamada (inclusive métodos, construtor de ancestral, corpo genérico importado, defaults de campos e rotinas da biblioteca) é elaborado segundo a origem léxica dessas operações. Isso é obrigatório também após incorporar corpos, desvirtualizar ou especializar. As políticas de uma especialização devem viajar com as operações copiadas; não contam como argumento genérico implícito. Expressões de argumentos continuam avaliadas uma vez, da esquerda para a direita, após resolver/reter receptor quando aplicável.

~~~tata
função valor_padrão() -> inteiro:
    valor = 7
    retornar valor

função identidade[T](valor: T) -> T:
    retornar valor

detalhar(tipos.inteiro = inteiro64):
    fixo = valor_padrão()
    inferido = identidade(7)
    mostrar(fixo, inferido)
~~~

fixo é inteiro32, porque definição/assinatura de valor_padrão permanecem as mesmas. inferido é inteiro64, porque o argumento de identidade está no chamador e constitui evidência flexível autônoma. Uma chamada a identidade::[inteiro8](7) fornece contexto explícito inteiro8 e não uma alteração global do corpo. Funções que recebem argumentos explicitamente tipados continuam recebendo tipos especificados, não o padrão do chamador. Não duplicar uma instância genérica unicamente por política física diferente na chamada; identidade é a da regra DEC-87, e adaptação de ABI/planos locais não altera a chave nominal.

#### S07.4.4 Conflitos e diagnósticos independentemente de uso

Conflitos de configuração estáticos (avaliados sobre P_B, inclusive herança):
- otimização = nenhuma em conjunto com otimização.verificações = eliminar_com_prova: E0704;
- otimização = nenhuma em conjunto com otimização.incorporação = preferir ou exigir: E0704.

Nenhuma e manter, ou nenhuma e evitar, são compatíveis. Uma solicitação explícita obrigatória de armazenamento, compactação ou transferência continua válida sob nenhuma quando realizável; seleção de representação e mecanismos físicos necessários a uma escolha estrita não são transformações opcionais do perfil. Se não forem realizáveis, há erro de obrigação física, não fallback. memória.armazenamento = pilha e memória.alocação = dinâmica não são conflitantes (são entidades distintas). tipos.inferência = explícita e tipos.inteiro = natural8 não conflitam; anotação tem prioridade e literais autônomos internos podem ainda usar natural8.

O autor pode corrigir conflito herdado redefinindo a chave relevante no MESMO cabeçalho filho. A validade depende do conjunto final, não de ordem textual. Não é lícito confiar em ausência de chamadas/guardas para esconder conflito; um bloco com passar ou inalcançável também o contém.

~~~tata
detalhar(otimização.incorporação = exigir, otimização.verificações = eliminar_com_prova):
    detalhar(otimização = nenhuma, otimização.incorporação = evitar, otimização.verificações = automático):
        passar
~~~

A configuração interna não conflita, independentemente da ordem. No externo não há corpo de chamada a incorporar nem guarda elegível: a opção fica sem incidência, não falha porque não houve evento no domínio.

### S07.5. Tipos: alterar apenas pontos autônomos de elaboração

A regra de materialização de inteiro/decimal é a de 03, com o parâmetro de escolha autônoma fornecido por P. Verificar a aplicação de contexto em cada literal numérico simples (inclusive sinal direto/agrupamento da Etapa 03):

1. Quando há tipo esperado numérico aplicável ao literal (anotação direta, vínculo já tipado, parâmetro escolhido, caso contextualizado pelo seletor conforme 04 ou componente de literal estrutural), materializar nele se a regra original permite. Falha neste contexto é diagnóstico, sem escolher outro destino. Injeção em opcional mantém a única camada/invariância anteriores; contexto não inventa tipo para ausente, vazio/coleção sem parâmetros.
2. Se pela regra de operador binário exatamente um literal recebe tipo do outro operando conhecido, tentar esse tipo; se incompatível usar a escolha autônoma e resolver a união por domínio da Etapa 03. Excluir potência/deslocamento e operadores lógicos da contextualização conforme DEC-38. Não usar o tipo da variável de resultado para retipar operandos.
3. Sem contexto aplicável, usar o padrão autônomo: inteiro32/inteiro64 conforme faixa se automático; escolha inteira exigida se específica. Valor que não cabe na largura requerida é E0304, mesmo que inteiro64 pudesse contê-lo. Natural não admite valores negativos. Decimal autônomo é decimal64 por padrão, ou decimal32/64 solicitado; arredondar como DEC-34, sem NaN/infinito. Não transformar um literal decimal em inteiro ou um literal inteiro inexato em decimal por política.
4. Declarar/converter/operar/adaptar segundo as regras normais. Conversões explícitas diretas de literal usam a descrição matemática exata (DEC-42), não largura autônoma artificial antes da conversão. Converter expressão composta não retroage para alargar seu cálculo. Outras conversões implícitas permanecem somente as seguras; não estreitar nem converter componentes de coleções já tipadas.

~~~tata
detalhar(tipos.inteiro = inteiro8, tipos.decimal = decimal32):
    curto = 127
    largo: inteiro64 = 128
    taxa = 0.1
    preciso: decimal = 0.1
    explícito = inteiro64(128)
    mostrar(curto, largo, taxa, preciso, explícito)
~~~

Tipos: curto inteiro8; largo/explícito inteiro64; taxa decimal32 e preciso decimal64. Literal isolado 128 sem contexto dentro desta política é rejeitado. A expressão 127 + 1, se ambos literais autônomos inteiro8, possui resultado inteiro8 e a soma avaliada falha F0301; escrever destino largo: inteiro64 = 127 + 1 não transforma a operação em soma de 64 bits. Contextualizar um valor por anotação direta e forçar o tipo depois de um cálculo são coisas diferentes.

#### S07.5.1 Inferência explícita

tipos.inferência = explícita requer anotação sintática de tipo em toda declaração nova de variável local (formas nome = valor quando nome não existe, variável nome = valor sem anotação) e constante local daquela região. Usar nome: Tipo = valor, variável nome: Tipo = valor ou constante nome: Tipo = valor, respeitando DEC-39/40. Não proibir inferir os tipos de expressões internas, materialização estrutural, argumentos genéricos, variável introduzida por para (tipo do elemento determinado pelo contrato do laço), nem reatribuição ordinária a vínculo já existente. Não exigir repetir tipos de parâmetro/campo, que já são especificados fora do domínio da política. Ausência de anotação nova: E0705 (independe de o tipo ser dedutível).

~~~tata
detalhar(tipos.inferência = explícita):
    idade: inteiro = 24
    constante LIMITE: inteiro = 30
    idade += 1
    para elemento em [1, 2, 3]:
        mostrar(elemento)
    mostrar(idade, LIMITE)
~~~

#### S07.5.2 Sobrecarga, genéricos e OO

Substituir somente a materialização autônoma de folhas numéricas flexíveis no algoritmo das Etapas 05–06. A sondagem contextual candidata usa a mesma regra de literal direto; não pré-converter literal em valor fixo antes de sondar. Uma falha de elaboração autônoma pode deixar informação autônoma ausente (não inventar tipo) e ainda permitir que candidata concreta forneça contexto representável. Para genericidade, evidência ausente não vira argumento arbitrário; evidência rígida é prioritária, seguida da flexível conforme DEC-83. Para listas, mapas, opções e tuplas literais, propagar contexto e elaborar as folhas; aplicar uniões normais/invariância. Valor já tipado de classe/registro/coleção é rígido. Respeitar a relação nominal de 06.

Ranking de (I, G, B), comparação de graus, dominância e desempate por assinatura concreta permanecem inalterados. A escolha pode mudar licitamente por mudança da evidência autônoma de um literal; não por um pedido de performance. Ausência de candidatas é E0505, ambiguidade E0507 e argumento explícito/limite segue E0506. Não consultar resultado esperado, identidade dinâmica, tamanho físico, custo de cópia, corpo, ordem, distância nominal ou capacidade de inline para desempatar.

~~~tata
função largura(n: inteiro32) -> texto:
    retornar "32"

função largura(n: inteiro64) -> texto:
    retornar "64"

mostrar(largura(7))
detalhar(tipos.inteiro = inteiro64):
    mostrar(largura(7))
    mostrar(largura(inteiro32(7)))
~~~

Saída lógica esperada (sem execução nativa ainda): 32, 64, 32 em linhas distintas. A literal 7 muda de tipo autônomo no segundo caso; a conversão explícita do último argumento fixa o tipo. Se escolher inteiro8 e o literal 128 não possuir tipo autônomo, uma candidata cujo parâmetro inteiro64 o comporte ainda pode ser válida. Havendo duas rematerializações de grau equivalente sem dominância, diagnosticar ambiguidade; não cair no default antigo só para desempatar.

### S07.6. Memória: controlável sem ponteiros ou desalocação manual

Este documento NÃO escolhe entre contagem de referências, coleta, propriedade/empréstimos ou combinações. Define a fronteira de responsabilidade para o planejador de memória da Etapa 08 e o verificador de IR. Toda escolha deve ser expressável usando representação/tempo de vida comprovadamente seguros e submetida a testes reais posteriores. O compilador do futuro não pode aceitar exigência sem possibilidade de satisfazê-la.

#### S07.6.1 Entidades e sites diferentes

| Chave | Evento ao qual se aplica | Fora do domínio |
|---|---|---|
| memória.armazenamento | materialização do vínculo local de variável, incluindo vínculo novo de para na região | constante de compilação, parâmetro/resultado do mecanismo de chamada, vínculo antigo reatribuído, campo/elemento já armazenado, alocação do conteúdo apontado |
| memória.alocação | nova região de armazenamento gerenciado de payload/instância atribuída diretamente à operação no código da região (literal de coleção, concatenação que cria conteúdo, cópia que cria backing, criação de instância no site do construtor) | mero handle/local escalar, reuso sem nova alocação, internos de função/runtime chamado que não sejam parte da operação elaborada no site, alocação preexistente |
| memória.transferência | aquisição de valor a partir de lugar inicializado (declaração/atribuição, argumento por valor, retorno, componente de agregado quando adquire um valor de lugar) | observação/consulta de tipo/comparação/recepção ordinária de método, literal/temporário que não é aquisição de lugar, constantes elaboradas como valor, buffers internos fixados por ABI |

Vínculo local significa uma posição lógica (pode ser escalar ou handle/referência). Payload significa os dados gerenciados necessários para representar o conteúdo lógico ou uma identidade de objeto. Um handle na pilha pode referir conteúdo dinâmico; pedir ambos não é contradição. Uma atribuição a vínculo externo não muda o armazenamento do vínculo, mas pode criar payload novo segundo a política local. Um objeto construído no chamador atribui a alocação de instância ao site da construção; os padrões e demais alocações dentro de código da definição mantêm seu contexto lexical próprio. Para intrínsecos/bibliotecas, classificar a fronteira de lowering/operação/dados de forma estável e explícita no relatório; não alegar que uma política configura todas as alocações internas de uma chamada.

As opções atuam sobre materializações lógica e fisicamente necessárias no domínio definido. Se o compilador prova que o próprio slot/backing/transferência/temporário é dispensável sem mudar efeitos, vida lógica, identidade, falha relevante ou resultado (conforme semântica de recursos da Etapa 08), a eliminação legal não cria uma alocação fictícia para obedecer pilha/dinâmica/copiar/mover; relatar eliminada_por_prova. Sob otimização = nenhuma, não invocar eliminação OPCIONAL para contornar uma exigência. Se a forma lógica sequer gera evento, não_aplicável. Não confundir impossibilidade de cumprir uma prova necessária com não_aplicabilidade.

#### S07.6.2 pilha e dinâmica (estritas quando materializados)

* pilha: posição/alocação fica em armazenamento automático limitado de ativação da rotina, com tamanho, capacidade e alinhamento demonstrados, endereçamento gerenciado e tempo de vida que cobre todo uso válido. O limite de pilha/frames, recursão, quantidade de instâncias simultâneas e tratamento de exaustão será fixado em 08. Não permitir escape incompatível, alias suspenso depois de invalidar vida, alocação variável ilimitada nem aceitar ponteiro para frame encerrado.
* dinâmica: posição/alocação materializada obtém armazenamento gerenciado dinâmico conforme 08, capacidade e tamanho verificados, referências vivas, liberação segura e tratamento de falha. Não é acesso do programador a malloc/free, não promete coletor específico e não obriga dupla alocação desnecessária (se o evento já é dispensável por prova, caso anterior).
* automático: planejador pode escolher legalmente dentre meios suportados/otimizações, sem inventar prova. Não promessa de que sempre vá à pilha ou sempre ao heap. Inspeção informa a escolha e a justificação no plano real.

Se não houver prova suficiente ou backend não possuir capacidade para a estratégia estrita necessária, E0706. Não promover pilha a dinâmica silenciosamente, nem fazer inverso. Se não há materialização compatível possível, recusar o programa daquela forma; sugerir retirar/resetar a exigência ou reestruturar legitimamente vida/limites. Se automaticamente nenhuma estratégia segura existir, erro de implementação/recurso apropriado, nunca memória inválida. Segurança prevalece inclusive nos perfis de velocidade e depuração.

~~~tata
detalhar(memória.armazenamento = pilha, memória.alocação = dinâmica):
    itens = [1, 2, 3]
    mostrar(itens)
~~~

Contrato exemplificado: armazenamento do vínculo itens em pilha (quando materializado), backing da lista dinâmico (quando materializado). A compilabilidade concreta depende de provas/representações de 08. Não é promessa de contagem de bytes ou de alocações. Se uma instância precisaria sobreviver ao frame e o autor exige pilha para essa alocação, a exigência não pode ser cumprida quando não houver representação alternativa comprovada. Uma posição apta a permanecer viva em frame ancestral não é invalidada só pela saída lexical do bloco; vida física deve respeitar a vida lógica definida, e não se pode prolongá-la retendo recurso observavelmente sem necessidade.

#### S07.6.3 copiar e mover (estritas quando aplicáveis e materializados)

As operações existentes de Tatá têm semântica de aquisição/cópia lógica: valor composto contém seus valores e referências componentes, e referências de classe copiam identidade, não objetos. Os comandos não introduzem nova operação de invalidar origem, semântica linear ou sintaxe de empréstimo.

* copiar: para aquisição de lugar cujo valor exige materialização, obter a cópia explícita da representação daquele valor. Partes com semântica de valor mutável materializadas devem ter backing independente quando a opção incide; imutáveis podem compartilhar armazenamento seguro; componente que é referência de classe/interface preserva a mesma identidade e a aquisição segura de sua referência. Não transformar copiar de objeto em clone profundo nem separar aliases de classe. Se não houver mecanismo seguro de copiar conforme as regras de recursos, rejeitar. O domínio não inclui meras leituras ou materialização de temporário sem lugar.
* mover: exigir transferência segura da representação/recurso de uma aquisição de lugar já inicializado, quando materializada. Só permitir se a análise de fluxo, lugares/aliases, observações, reservas e vida prova que substituir a materialização por transferência não invalida um uso posterior observável da origem (nem dos seus aliases, componentes ou caminhos de falha). Um handle pode ser transferido preservando todas as demais referências; isso não demonstra unicidade do objeto. Não criar cópia da origem apenas para mover a cópia e registrar falsamente transferência exigida. Não marcar origem como ausente/null, não mudar seu tipo nem conceder nova operação observável de usar valor movido. Sem prova, E0706; não cair para cópia implícita.
* automático: escolher cópia, compartilhamento com garantia de semântica de valor, transferência comprovada ou eliminação, conforme planejamento de 08.

O programador declara a exigência, não certifica que a origem é morta. O compilador deve verificar todas as rotas (incluindo falha, retorno, laço e alias). O exemplo é intenção de planejamento:

~~~tata
origem = [1, 2, 3]
detalhar(memória.transferência = mover):
    destino = origem
    mostrar(destino)
~~~

A transferência só pode materializar com evidência do planejador. Se inserir mostrar(origem) depois, e a transferência tornasse essa leitura inválida, rejeitar a exigência ou (somente se semanticamente possível) cumprir por representação que demonstre a preservação integral das observações; nunca manter uso de memória invalidada. Não substituir teste de alias por contagem ad hoc de usos. Reservas de DEC-60 e aquisição de receptor/argumentos continuam intactas, inclusive se código for incorporado. Liberação e publicação de construtores continuam DEC-104–107.

### S07.7. Representação de agregados

dados.representação aceita canônica, compacta e automático; não muda o tipo canônico nem o valor observável, não altera ABI pública, layout nominal de classe/registro estabelecido por definição, assinaturas, igualdade, política de bytes de arquivo ou protocolo de rede. Não há reflexão de endereços/representação interna nesta versão.

**Domínio:** nova materialização interna de valor agregado (tupla, opcional, registro concreto), atribuída a uma operação na região, em vínculo local novo ou temporário interno elegível. Inclui instância concreta de registro genérico. Outros tipos isolados, posição já existente (reatribuir não relayout), layout de campos em objetos, células de coleções/variáveis/parâmetros de definição externa e buffers obrigatórios de convenção de chamada não são redefinidos pelo bloco. Caso seja necessário adaptar representação no interior de operação ou atravessar fronteira, geram-se eventos de adaptação obrigatórios à representação do destino, não nova exigência de compactação para o buffer canônico. Uma lista pode conter agregado em formato decidido por seu contrato interno/ABI; detalhar não altera a representação de elemento preexistente. Não oferecer layout arbitrário/endian/offset fornecido pelo programador.

* canônica obriga armazenamento materializado elegível no layout canônico do tipo para alvo (DEC-48 e futuros layouts 08). Não exige slot fictício para agregados eliminados legalmente. automático usa layout canônico para materialização inicial; otimizações permitidas podem selecionar representações internas equivalentes se provadas e compatíveis com as restrições. As escolhas realizadas devem ser inspecionáveis.
* compacta obriga representação sem preenchimento de alinhamento entre componentes nem no fim, recursivamente, para agregado fixo admitido (abaixo). Verificar compatibilidade estrutural mesmo se o valor nunca se materializar por otimização; se o agregado não for do conjunto fixo, E0707. Não reduzir número de bits de escalares ou tag nem compactar por descarte de informações.

#### S07.7.1 Algoritmo de layout compacto fixo

Conjunto permitido: escalares booleano (1 byte), inteiros/naturais 8/16/32/64 (1/2/4/8), decimal32/64 (4/8), caractere (4); valores fixos recursivos de tuplas, opcionais e registros concretos contendo somente componentes desse conjunto. Escalares isolados não são alvos de representar agregados; a regra informa o tamanho de suas folhas. Nome de alias é o tipo canônico. Resolver parâmetros de registro genérico antes de layout. Ordem dos componentes é ordem de definição da tupla/registro, nunca reordenar. Excluir vazio, texto/lista/dicionário, referências de classe/interface, intervalo e qualquer tipo com layout não fixado neste recorte; excluir agregados que os contenham recursivamente. A dependência de tamanho inline já deve ser acíclica pelas regras de 03/05/06. Nenhuma informação de GC/ARC, ponteiro ou tamanho dinâmico é presumida.

Definição C(t) de tamanho compacto:
- escalar: tamanho canônico em bytes, com acesso físico permitido somente da forma segura;
- tupla/registro: max(1, soma C(campo_i)), offsets por somas de tamanhos precedentes;
- registro vazio: 1 byte marcador, como DEC-48;
- opcional[T]: 1 byte de tag, seguido de C(T) bytes reservados ao payload, tamanho 1+C(T). Tag válida 0 para ausente, 1 para presente conforme contrato canônico; payload ausente não está ativo e nunca é lido/utilizado para igualdade, retenção, liberação ou conversão. Não serializar bytes indeterminados nem ler padding;
- alinhamento da representação compacta: 1 byte (inclusive folhas em offset não alinhado). Não diminuir requisito real de alinhamento de uma instrução nativa por mentira; gerar acesso bytewise/cópia a temporário alinhado/instrução válida para desalinhamento no alvo, com tamanho e faixa de acesso provados.

Estouro de soma/multiplicação/layout/capacidade, offsets fora do objeto, tamanho inalcançável, potencial acesso inválido e incompatibilidade não se resolvem truncando inteiro, fazendo cast cru ou declarando metadados LLVM de alinhamento incorretos. Verificador de layout/prova de adaptação precisa estabelecer obrigações; E0707 se não é realizável. Os oráculos calculam inteiros matemáticos, não executam instruções desalinhadas.

| Tipo | Canônica (bytes, alinhamento) | Compacta (bytes, alinhamento) | Offsets canônicos → compactos |
|---|---:|---:|---|
| tupla[booleano,inteiro64,caractere] | 24, 8 | 13, 1 | 0/8/16 → 0/1/9 |
| opcional[inteiro] | 8, 4 | 5, 1 | 0/4 → 0/1 |
| opcional[opcional[inteiro]] | 12, 4 | 6, 1 | 0/4 → 0/1 (payload recursivo) |
| tupla[inteiro16,booleano] | 4, 2 | 3, 1 | 0/2 → 0/2 |
| registro vazio | 1, 1 | 1, 1 | marcador |
| Envelope[opcional[inteiro64]] do exemplo | 24, 8 | 10, 1 | 0/8 → 0/1 |

~~~tata
registro Envelope[T]:
    indicador: booleano
    conteúdo: T

detalhar(dados.representação = compacta):
    dados: tupla[booleano, inteiro64, caractere] = (verdadeiro, 100, 'A')
    caixa = Envelope::[opcional[inteiro64]](verdadeiro, presente::[inteiro64](40))
    mostrar(dados, caixa)
~~~

Os 24 → 13 bytes da primeira tupla representam redução matemática de 11/24 ≈ 45,8% dessa materialização. Não incluem alocador, handles, stack frame, adaptação, alinhamentos externos, código, caches ou processos; podem até piorar desempenho por acesso desalinhado. Somente testes em 08/implementação medirão impacto.

#### S07.7.2 Fronteiras e adaptações

Layout interno é metadado do valor físico, não identidade de tipo. Leitura/operação semântica obtém componentes tipados, não comparação binária de padding. Ao passar para representação do parâmetro, retorno, destino, posição externa ou ABI fixada, adaptar de modo explícito no plano: carregar somente componentes válidos com acesso seguro, transferir/construir em layout destino, manter estados/identidade/vida e validar alinhamento, tamanho e segurança. Para opcional ausente, não acessar payload. Se não puder adaptar sem violar invariantes, E0707. Layout canônico de interfaces/exportações permanece fixado independentemente do chamador; bibliotecas não devem deduzir representação interna pela política de origem.

Regra de etapa: somente o layout fixo acima foi calculado e testado em modelo. Layout de classes/objetos e buffers dinâmicos, ABI binária concreta e custos precisam ser definidos em 08; nenhum número é inventado para eles. Especificar suporte seguro, inclusive quando canônica se aplica a agregado contendo tipos dinâmicos. A exigência não pode permanecer pendente em um executável aceito; durante projeto/inspeção dos oráculos, marcar pendente claramente.

### S07.8. Tratamento de falhas — integração final

A disciplina de origem da especificação abaixo é refinada pelos canais/resumos de S08 §§7–9 e pela API de S09. C07 é a regra de integração (F09 incluídas). Referências a futuro mecanismo de captura são históricas; captura já está especificada. Nenhuma operação recuperável se torna ausência fora de seu contrato.


A propagação e recuperação nativas, erros de recurso, fronteiras de rotinas, limpezas, mecanismos de exceção/resultado, síncronos ou futuros, serão especificados em 08. Nesta etapa o que já constitui falha ou opcional em 03–06 NÃO muda. Introduzir política de DISCIPLINA estática:
- automático: usar o procedimento normal de falha definido pelo contrato da operação (e seu mecanismo de propagação/tratamento ao ser definido em 08).
- propagar: declarar expressamente a aceitação do fluxo de falha normal para as operações locais sob essa política. Tem a mesma semântica do procedimento normal; não captura, ignora, converte em ausente, adia, encerra por outro caminho, nem desvia um mecanismo válido de recuperação externo. É também forma de reconhecimento explícito de região.
- explícito: exigir, por operação da região, análise de todos os possíveis códigos de falha abrangidos abaixo e reconhecimento explícito de cada caminho que não foi demonstrado impossível. Se existir falha externa residual sem reconhecimento, E0708. A regra é checagem de compilação, não inserção de catch default ou conversão para outro tipo. Até 08, reconhecer por sub-região propagar, retirar a causa usando uma operação já definida que produza valor opcional em seu contrato, ou prova válida do compilador. A Etapa 08 definirá como reconhecer tratamento/propagação explícitos adicionais sem quebrar esta disciplina.

Domínio mínimo obrigatório: as falhas de dados/operações estabelecidas em 03–06 (F0301–F0308 e F0401–F0407), incluindo falhas de argumentos, guardas, inicialização/efeitos do receptor e dos corpos chamados quando propagadas à operação. Um tipo opcional de retorno, por si só, não significa ausência de outros efeitos/falhas. Futuros códigos de recurso/OS ainda não definidos não são fingidos inexistentes; em 08 definir seus conjuntos e integração, antes de declarar segurança/semântica nativa completa. A disciplina explícita não é hoje uma afirmação de que um programa nunca falhará.

| Grupo | Falhas existentes | Observação |
|---|---|---|
| Numéricas/conversão | F0301 overflow, F0302 divisor zero, F0303 conversão inválida, F0304 domínio inválido | Não alargar, truncar ou envolver silenciosamente |
| Agregados/opção | F0305 índice, F0306 payload ausente, F0307 chave não encontrada, F0308 chave duplicada | Operação de consulta opcional tem contrato próprio |
| Entrada/saída | F0401 EOF exigido, F0402 transporte de entrada, F0403 codificação inválida, F0404 escrita/flush | ler_opcional pode representar EOF, não elimina falha de transporte |
| Fluxo/alias | F0405 contagem negativa de repetir, F0406 passo zero, F0407 mutação de lugar reservado | Provar ou manter o fluxo de falha |

#### S07.8.1 Cálculo das obrigações

O frontend/plano deve enumerar as possíveis falhas que cada operação pode deixar sair de seu contrato. Associar cada falha a condição, posição, operação e possível destino lógico. A análise de efeitos usa um resumo conservador para cada chamada conforme seu alvo estático/dinâmico válido (união de possíveis implantações vivas do despacho, especializações, efeitos de intrínseco e implementação). Resumos recursivos exigem análise conservadora por ponto fixo; se não puder resolver a informação suficiente, registrar resumo_indeterminado, jamais supor função sem falhas. A análise da implementação de rotinas externas/IO/runtime e a fronteira de verificação pertencem a 08–10; o contrato interno não é um segundo sistema de efeitos de usuário.

Para cada falha conhecida, prova de impossibilidade (por faixa, inicialização, não ocorrência de alias, etc.) remove a obrigação de reconhecimento, mas não necessariamente uma guarda física (manter pode exigir sua presença). Prova de não executar uma operação dinâmica é válida somente se controle e análise estabelecerem isso de modo correto; não dispensa análise estática do código. A possibilidade residual sem prova deve ser reconhecida por tratamento/propagação expressamente definido no escopo futuro de 08, ou pelo contexto local propagar/automático. Sob explícito, resumo indeterminado impede aceitação sem reconhecimento. O chamador sob explícito deve reconhecer resíduos de chamada ainda que o corpo chamado estivesse em bloco propagar; o inverso também vale: reconhecimento do chamador NÃO dispensa a disciplina explícita da definição do corpo. Não sacrificar segurança ou omitir caminho para facilitar compilação.

#### S07.8.2 Valores opcionais continuam valores

Uma tentativa que já tinha contrato de retornar opcional para uma condição prevista (ex.: `tentar_converter::[inteiro](texto)` por falha da própria conversão, consulta opcional de coleção segundo 03, ler_opcional por EOF) não é falha residual por aquela condição. Não fazer automático de inexistência a exceção, nem converter todas as falhas de argumento em ausente. A avaliação do argumento ainda pode falhar F0303 antes de a tentativa começar (DEC-42). obter_valor(uma_opção) pode falhar F0306 se ausente; somente prova de presença válida no ponto de uso ou reconhecimento do fluxo atende explícito. A prova não pode continuar válida depois de atribuição/alias que invalide a informação.

~~~tata
detalhar(erros.tratamento = explícito):
    resultado = tentar_converter::[inteiro]("123")
    # O resultado é opcional[inteiro], não uma falha F0303 externa
    detalhar(erros.tratamento = propagar):
        mostrar(resultado)
~~~

Não inventar garantia de que mostrar nunca falha: sua falha F0404 é expressamente aceita no bloco interno. A conversão numérica de texto literal, no seu domínio previsto, deixa presença/ausência como valor. Chamadas a ler e ler_opcional podem produzir falhas F0402/F0403, logo, onde existir explícito, precisam reconhecimento ou uma prova de impossibilidade que não dependa de hipótese indevida sobre ambiente. O contrato de recursos ainda não está fechado.

~~~tata
detalhar(erros.tratamento = explícito):
    detalhar(erros.tratamento = propagar):
        linha = ler()
        mostrar(linha)
~~~

propagar aninha-se sem captura nem alteração dos códigos definidos e sem pular limpezas. Redefinir erros.tratamento = automático restaura disciplina normal local, explicitamente, não é opção insegura. No futuro, tratar erros sem abandonar disciplina exige mapeamento do tratamento definido em 08, não inventar um lançamento/try/catch nesta etapa; suas palavras reservadas continuam na classificação de 02. Erros estáticos de sintaxe, tipo, regra de escopo, constantes e impossibilidade estrutural NÃO são valores que o autor possa propagar ou ignorar. Avaliar uma constante inválida continua diagnóstico E conforme 03; propagar não permite geração de código a partir dela.

### S07.9. Otimizações verificáveis e objetivos

#### S07.9.1 Perfil

otimização = equilibrada, velocidade, tamanho indicam objetivo/preferência de planejamento de transformações. Não estabelecer porcentagem de performance, mapeamento obrigatório a um nível LLVM -O, prazo de compilação ou garantia de escolha ótima. equilibrada espera compromisso; velocidade favorece redução de trabalho executado respeitando custos e prova; tamanho favorece menor código/representação quando lícito; nenhuma **veda transformações opcionais** de operações de sua origem léxica (por exemplo incorporação, elisão opcional de guardas, remoção opcional de materialização e desvirtualização opcional), não desliga normalização/verificação, resolução de tipo/assinatura, avaliação normativa de constantes, produção de executável, lowering obrigatório, seleção de instruções legal, adaptação de ABI nem mecanismos necessários a uma exigência física expressa. Não exigir binário textual pareado "uma instrução por linha". Código não executado continua analisado.

Perfil pode ser sobrescrito em bloco; se inlining, ligação ou uma transformação cruzar fronteiras, cada obrigação acompanha a operação de ORIGEM. O objetivo do chamador não permite remover guarda que o corpo determinou manter, promover divisão não segura, ignorar mutação/efeitos em chamada, descartar aquisição de receptor, converter I/O em outra ordem, ler payload ausente ou eliminar liberação exigida. Se não puder particionar/representar restrições de forma confiável, recusar exigência estrita ou não aplicar preferência. Não contornar nenhuma via passes opacos do backend.

#### S07.9.2 Verificações

otimização.verificações opera sobre a necessidade física de verificações dinâmicas de segurança/correção. Não muda qual operação lógica tem condição de validade, resultado, código de falha, avaliação prévia ou efeito.

- manter: preserve guardas dinâmicas de operações alcançáveis/materializadas do domínio, inclusive quando prova do valor permitiria elisão. A normalização semântica obrigatória de uma construção sem guarda dinâmica (como avaliação de literal/constante válida) não obriga fabricar teste, nem preservar código comprovadamente não executado. Um perfil de velocidade não revoga manter.
- eliminar_com_prova: eliminar a guarda dispensável para a qual a implementação já obteve e verificou certificado válido, aplicável ao evento no plano, e cuja transformação preserve efeitos/ordem; trata-se de requisito condicional, e não promessa de descobrir toda prova matemática possível. Sem prova válida, manter guarda e explicar motivo, não é E0709 por ausência de prova. Se declarou prova utilizável no plano e não consegue executar sua elisão exigida mantendo as demais restrições, diagnosticar E0709. Não inventar, relaxar ou esconder obrigação; resolver conflito de nenhuma antes de planejar.
- automático: escolher apenas elisões comprovadas quando permitidas pelo objetivo/outros requisitos; caso contrário conservar. Um algoritmo de prova incompleto é aceitável se conservador; uma prova incorreta não é.

O registro de prova precisa incluir tipo/domínio, condição, premissas, origem, vida e efeito de mutações, relação de dominância/fluxo aplicável e versão do verificador. Eliminá-la não elimina a representação lógica da operação verificada. Exemplos de obrigações: índice dentro dos limites da coleção estável DURANTE acesso, divisor não zero e divisão sem overflow, resultado dentro das faixas, conversão exata, tag presente, lugar reservado íntegro, campos inicializados e vida de objeto. Não confundir prova de uma dessas pré-condições com todas as outras. Se transformação invalida premissas, reparar prova ou reinserir guarda; se exigência estrita não puder ser honrada após reparo, rejeitar. Não inserir metadado de otimização que pressuponha UB para situações Tatá que devem produzir falha definida.

~~~tata
detalhar(otimização = velocidade, otimização.verificações = eliminar_com_prova):
    dados = [10, 20, 30]
    para posição em intervalo(tamanho(dados)):
        mostrar(dados[posição])
~~~

O exemplo dá oportunidade de provar índice/estabilidade e então eliminar guarda; **não é resultado de análise de fonte nem de benchmark**. intervalo e para seguem 04; conversões/contagem continuam válidas (tamanho é natural64). Se dados puder ser alterado durante avaliação relevante, premissa antiga não basta. A guarda permanece até prova real da invariável e de todas as condições exigidas.

#### S07.9.3 Incorporação de chamadas

otimização.incorporação refere-se à incorporação direta (inlining) de corpos de rotinas Tatá de usuário no site da chamada. Chamada a função normal, método, construtor/ancestral e despacho virtual/interface com ou sem alvo único estão no domínio quando invocam corpo de usuário; intrínsecos sem corpo Tatá e implementação interna opaca do runtime não estão. Fazer lowering de intrínseco não é afirmar incorporação de corpo. Para qualquer corpo incorporado, provar alvo precisamente o que a chamada lógica resolveria em todas as execuções relevantes, corpo disponível, preservar argumentos/ordem, reservas/alias, retorno, falhas, acesso privado do contexto de definição, tempo de vida, escopo, inicialização e origens de políticas. Uma classe tem identidade inalterada. Desvirtualizar como meio de atender incorporação exige prova de alvo único; não é autorização para escolher o alvo pela classe aparente.

* preferir: tentar incorporar legalmente; registrar preferência_não_atendida se alvo/corpo/orçamento/prova/limitação impedir.
* exigir: mesma prova e orçamento seguro são obrigatórios nos sites aplicáveis; se não houver opção legal que a satisfaça, E0709. Uma chamada virtual sem alvo único comprovado não é sinal para recusar só a análise e chamá-la como se tivesse atendido. Recursão, ausência de corpo ou limite de expansão podem impedir. Não expandir infinitamente.
* evitar: manter barreira de chamada original (sem incorporação de corpo de usuário; lowering obrigatório normal é permitido). Chamada não executada/materializada por eliminação devidamente demonstrada não exige criar corpo/instrução fictícia.
* automático: seleção segura de acordo com objetivo do planejador.

Limites de crescimento e especializações anteriores (DEC-87/88) continuam requisitos; definir limites do algoritmo físico em 08. Nenhuma combinada a preferir/exigir conflita mesmo que não haja chamadas. Incorporação em um chamador que a exige não autoriza transformações opcionais CONTRÁRIAS às restrições das operações de definição. Se impossível preservar políticas através de transformação/LLVM/ligação, E0709 quando exigida; preferência não exige esse risco.

~~~tata
função dobro(n: inteiro) -> inteiro:
    retornar n * 2

detalhar(otimização.incorporação = preferir, otimização = velocidade):
    mostrar(dobro(12))
~~~

Formato/resultado lógico não depende de incorporação. A multiplicação continua verificada e segue o tipo do parâmetro; se corpo não for incorporado, relatório informa a escolha. O comando NÃO estabelece uma meta não mensurada de "mais de X% rápido".

### S07.10. Arquitetura de compilação e equivalência

#### S07.10.1 Uma única elaboração semântica

Manter a mesma pipeline de DEC-06/09/30/50/69/89/94/124; não compilar modo iniciante por caminho distinto. Fluxo de referência para frontend/planejamento:
1. Parser da gramática única (tokens/AST/posições). Validar sintaxe e cabeçalhos de política no namespace próprio. Guardar forma literal, lista e posições.
2. Elaborar blocos (P0 e pilha P imutável lexical) com a mesma resolução de nomes, tipos, sobrecarga, contextos, genéricos/subtipagem, análise de inicialização/escopo e regras de mutabilidade/fluxo. Inserir escolha autônoma numérica e verificação de inferência no mesmo algoritmo para todos os programas.
3. Normalizar AST para a única Tatá IR tipada: eventos lógicos de vínculo, literal materializado, conversão/adaptação/injeção, chamada escolhida, identidade/reserva, cópia lógica/snapshot, construção/vida, efeitos e verificações/fluxos de falha explícitos. O texto de detalhar é consumido, deixa metadados de origem/restrição; não é chamada, valor, operação de escrita de flag, declaração de função ou modalidade de tipo. Preservar entrada/saída de escopo onde afete vida/nomes/limpeza/controle.
4. Fazer análise de obrigação/vida/efeito e plano físico na mesma IR (anotações de representação/transferência/guardas, origem por operação). Validar toda exigência estrita aplicável, prover evidências e registrar preferências. Não substituir decisão inválida por default oculto. O verificador de IR confirma propriedades após elaborações/genéricos/transformações.
5. Otimizar quando legal sob metadados/obrigação, baixar à IR do backend e gerar código nativo/vincular conforme arquitetura inicial. A política permanece rastreável durante passes e é verificada; não oferecer um modo de baixar operação diferente só por usuário iniciante. Segurança verificada, não suposta por flag de otimização. Plano de memória/falhas será completado em 08. Em inspeção não executar código do usuário, e emissão/vinculação de executável não é necessária para descrever escolhas do plano.

O perfil automático não tem custo obrigatório de testes de "modo" em execução, tabelas mutáveis de configuração, reflection do runtime ou serviço para resolver opções. Pode haver custo real de guardas, materialização, memória, adaptações e limpezas requeridas pelo significado do programa, não custo de manter dois dialetos.

#### S07.10.2 Regra precisa de equivalência (MET-11)

O contrato de 01 é: se escolha automática resolver A e exigência explícita compatível fixar A na operação, com o mesmo contexto e demais regras, ambas percorrem a mesma regra semântica e produzem a mesma operação IR tipada normalizada. Ex.: literal autônomo 10 por default em inteiro32, literal 10 cuja política exige inteiro32 e declaração 10 diretamente contextualizada por inteiro32 geram a mesma constante lógica, sem distinção no tipo. Opções que só restringem planejamento físico não alteram semântica; explicitar alternativa B de tipo pode mudar operação, sobrecarga ou valor legitimamente. Não prometer equivalência de programas arbitrários por normalização ou igualdade de saída em alguns exemplos.

Comparar projeção semântica determinística da IR antes das escolhas físicas e otimizações opcionais. Conservar identidade canônica de entidades (módulo, tipo/assinatura e argumentos de genérico), tipos de intermediários, valores (bits dos reais, não aproximação textual), identidade/vínculos relevantes, CFG/escopos/limpezas observáveis, ordem de avaliação/efeitos, destinos e códigos de falha, reservas e operações de valor/receptor. Excluir posição de fonte, escrita textual da anotação/alias, política física, origem automática vs explícita, prova de plano e offsets de storage. Usar ids estáveis/renomeação alfa só para identificadores internos/lógicos sem significado próprio; não fundir duas identidades observáveis nem ordenar efeitos por conveniência. Em edição equivalente do programa, ids e serialização não dependem de ordem incidental de hash maps, endereços do host, timestamps ou configuração regional. Hash (SHA-256 da serialização canônica UTF-8 versionada) é auditoria prática; compare a estrutura para conformidade, não use hash como prova isolada de equivalência.

Os dois exemplos abaixo possuem o MESMO bloco/escopo e literal/declaração/chamada equivalentes:

~~~tata
detalhar(tipos.inteiro = automático):
    quantidade = 10
    mostrar(quantidade)
~~~

~~~tata
detalhar(tipos.inteiro = inteiro32):
    quantidade: inteiro = 10
    mostrar(quantidade)
~~~

A segunda tem origem explícita; os atributos lógicos relevantes são os mesmos. Uma versão ainda mais simples (fora de detalhar) usa a mesma operação, mas pode possuir arranjo de escopos/vida diferente; não apagar escopo para declarar igualdade integral. O autor pode comparar projeções correspondentes das operações; comparação do programa completo requer mesmo CFG/escopos relevantes. Pelo mesmo motivo, adicionar detalhar e mover declaração de vínculo para dentro não é refatoração equivalente se alterou visibilidade/vida. Uma solicitação inteira64 autônoma para o primeiro caso muda o tipo da operação; o relatório deve mostrar diferença, não forçar digest igual.

Para otimizações, comparar separadamente IR antes/depois e teste de equivalência (ordem e falhas incluídas); a IR otimizada pode organizar código e vida física de modo diverso. Íntegra binária/tempo/tamanho idênticos NÃO são exigidos por equivalência semântica. Dois planos com mesmas operações lógicas e layout/estratégia de memória diferentes devem ser distinguíveis na inspeção. Cache/identidade de artefato de compilação precisa incluir versão completa do compilador, alvo/runtime/ABI, política, perfil e parâmetros/opções/versões de dependências que influenciem código; digest semântico sozinho é insuficiente, não permitir colisão deliberada de escolhas físicas de instâncias.

### S07.11. Ferramenta de inspeção proposta

Interface de CLI da Etapa 01:
~~~text
tata inspecionar programa.tata
tata inspecionar programa.tata --formato json
tata inspecionar programa.tata --fase semantica --formato json
tata inspecionar programa.tata --fase otimizada
~~~

A interface é **projetada, não executável ainda**. Definir opções e distribuição definitivas em 09 de modo compatível. Nome ASCII tata e flags/seletores ASCII como semantica são convenções do executável/terminal, não sinônimos de palavras da linguagem. formato = texto (default) ou json. fase = plano (default), semantica ou otimizada. O driver usa as mesmas fontes/dependências, alvo, perfil, configuração e caminho de análise de compilar, offline. A fase filtra o ponto de vista do relatório e não é licença para ignorar exigência de validação de uma fonte. Se uma fase ainda não estiver disponível, reportar indisponibilidade/erro de ferramenta ou relatório parcial explicitamente; não fingir obter IR otimizada/objeto real. Não executar o programa, não obter entrada do usuário/relógio da execução, não carregar valores de memória de programa em execução, não transmitir código/diagnósticos pela rede por causa da inspeção; nenhum plugin/serviço obrigatório. Atuar localmente e resolver referências de arquivos conforme regras de módulos.

| Fase | Vista necessária |
|---|---|
| semantica | IR tipada canônica e decisões de elaboração (inferência, contextos, conversões, seleção, lugares, controle, efeitos/falhas lógicas, escopo, inicialização), digest/estrutura |
| plano | Metadados de origem e exigências, decisões de memória/layout/transferência/guardas, adaptação ABI e evidências ou falhas de planejamento, além da referência à semântica |
| otimizada | Transformações efetivamente feitas e não feitas com motivo, vínculos entre IR lógica e operações geradas/otimizadas, guardas conservadas/eliminadas, custo/estatística estrutural real se houver, não inventar tempo/execução |

O futuro executável de inspeção pode funcionar sem gerar arquivo .exe nem invocar main da fonte; não exige salvar arquivos temporários permanentes. Código de retorno 0 para análise/planejamento válido e vista pedida disponível; não zero para erro de fonte, exigência não satisfeita ou ferramenta indisponível (codificação fina em 09). É permitido apresentar diagnósticos e partes de análise independentemente válidas; relatório rejeitado não é IR integral aprovada/compilação concluída.

#### S07.11.1 Contrato de informação e versionamento

Saída texto PT-BR para aprender, com resumo (operações implícitas por categoria, decisões, origens, falhas/preferências), referências de fonte e expansão por evento. Saída JSON UTF-8 estruturada, determinística para mesma fonte/configuração/versão/ambiente de análise (ordem da fonte/ordem canônica documentada em vez de endereço ou chave aleatória); versões distintas do formato documentam mudanças, sem usar tradução de termos do sistema como ids. Versão inicial proposta para formato: "1". Campos mínimos do formato integral do futuro compilador:
- versão_formato, versão_especificação, versão_compilador, alvo, perfil, fase, módulos/arquivos relativos identificáveis, estado, completude da vista, digest_semântico quando a semântica integral é válida;
- regiões com id e intervalo de fonte, política efetiva completa por chave, origem da escolha (padrão, perfil, id do cabeçalho, reset + id), valor escrito/decodificado quando expresso, escolhas canônicas. Cabeçalhos inválidos com diagnóstico textual/espaço, sem política 'inventada';
- operações identificadas por id lógico de módulo + rotina/instância + ordem canônica local (e correspondência de site/span): local da fonte em linha/coluna segundo convenção de 02, regra/DEC aplicável, tipo/resultado, operandos lógicos, operações implícitas e ligação aos eventos físicos/transformações. Para instanciação e inline, posições e id de definição mais site de invocação; não confundir operação original com clone;
- razões de inferência/contexto (tamanho de literal e faixa, representação de bits), conversão implícita/explícita e injeção de opção, regras de avaliação/snapshot/reserva/limpeza, assinatura candidata escolhida e motivos do ranking (I,G,B) com candidata ambígua/rejeitada quando relevante, tipo/identidade lógica e alvo/slot/interface no despacho; informar prova de desvirtualização sem pressupor identidade dinâmica não provada;
- por decisão: chave, política efetiva, origem id, categoria, estado, escolha efetivamente feita (ou nula se não existe/pendente), razão compreensível, prova/obrigação id quando relevante, condição e ligação à operação; layout (bytes, alinhamento, offsets) somente se definido, tipo e adaptação; falhas residuais/reconhecidas, destino/limpeza lógica conforme 08;
- evidências: ids de certificados verificados, premissas/escopo, operação/condição que atendem, transformação e versão, rastreabilidade para verificação; não confundir uma alegação do autor com prova, ou simulação com certificado;
- incidência de cada opção declarada: número de operações/eventos aplicáveis sob sua origem (inclui herança não sombreada; exclui escolhas substituídas no filho), estado/resumo. Preferências sem operação aplicável não são promessa de transformação. Uma realização física pode abranger várias operações e deve indicar cobertura; se o bloco só contém passar e não há evento, indicar sem incidência;
- diagnósticos com código estável, severidade, trecho/posição, condição, origem da exigência (inclusive cabeçalho ancestral), causa e sugestão segura.

Não incluir timestamp/endereço do processo como id/digest. A saída local pode conter explicitação de literais do próprio código-fonte; não expor memória/endereço/entrada da execução, dados de ambiente alheios ou inventar informações de tempo real. Se uma ferramenta futura oferecer filtragem/ocultação em vista, a comparação canônica para testes precisa usar a projeção sem perda, não hash de um resumo omitido. Não deduzir desempenho ou segurança efetivamente testada pela presença de uma preferência no relatório.

#### S07.11.2 Estados de decisão

| Estado | Significado |
|---|---|
| automática | Regra/decisão automática efetivamente tomada e rastreável |
| selecionada | Objetivo de otimização escolhido, sem promessa de melhoria medida |
| aplicada | Requisito/pedido satisfeito no evento (inclui guardar teste quando eliminar_com_prova não tem prova) |
| não_aplicável | Operação fora do domínio ou ausência de operação pertinente; explicitar razão |
| eliminada_por_prova | Evento físico dispensado com evidência válida e permissões necessárias |
| preferência_não_atendida | Preferência recusada com causa (prova/corpo/alvo/orçamento/compatibilidade) |
| rejeitada | Requisito estrito/contradição inválidos; erro e indicação de origem |
| pendente | Exclusivo de relatório parcial/modelo em projeto ou fase indisponível; não equivale a decisão realizada em artefato aceito |

Não relatar preferência recusada como escolha aplicada. Incidências só utilizam o âmbito da política efetiva; uma regra independente pode barrar programa antes de planos, produzindo diagnóstico e estado rejeitado. Relatório rejeitado não tem digest válido de semântica integral neste protocolo; projeção parcial é identificada como tal. Quando semântica está definida mas o plano está pendente no projeto, separar completude semântica do plano físico e deixar explícito que nenhum executável foi validado.

#### S07.11.3 Exemplo de leitura

~~~text
Tatá — inspeção de referência v0.7.0 (cenário simulado, não compilador)
Região: raiz.1 — políticas explícitas de exemplo
Literal 10 → inteiro64 (tipos.inteiro, origem raiz.1)
Declaração v0: inteiro64 — tipo determinado
tupla[booleano,inteiro64,caractere] -> 13 B, alinhamento 1
    layout compacto; offsets 0/1/9; layout canônico de referência 24 B
Guarda de índice (F0305) -> eliminada_por_prova do cenário fixture-limite
Chamada exemplo.calcular(inteiro64) -> chamada conservada
    preferência de incorporação não atendida: falta de prova/capacidade
Alocação lista[inteiro64] -> pendente (planejamento da Etapa 08)
Nenhum programa executado, nenhum código nativo gerado.
~~~

O pacote tem cenario_inspecao.json (descritores) e inspecao_exemplo.json (saída reproduzida do oráculo). IDs dos certificados fixture-* são dados sintéticos; o modelo de exemplo não prova acesso desalinhado/índice/tempo de vida real. Sua vista é um subconjunto do esquema final (posições e alvos fornecidos, ids ordinais de operações, falhas, proveniência e digest restrito a descritores). Não confundir o executável tata inspecionar do projeto com o script Python de validação e não apresentar números de alocação que não foram obtidos.

### S07.12. Diagnósticos

Erros novos da disciplina/política, prefixo TATA- na interface:
| Código | Situação | Sugestão segura |
|---|---|---|
| E0701 | Chave fora do catálogo | Mostrar chaves válidas próximas (grafia sem alteração automática) |
| E0702 | Forma/valor de opção inválido | Mostrar formas e valores aceitos, sem executar expressão |
| E0703 | Chave repetida no mesmo cabeçalho | Indicar ambas as posições, conservar só escolha intencional |
| E0704 | Mapa efetivo contraditório | Indicar origem de cada chave e como resolver/resetar |
| E0705 | Novo vínculo sem anotação sob inferência explícita | Indicar forma nome: Tipo = expressão |
| E0706 | Armazenamento, alocação ou transferência exigida impossível/não demonstrada | Indicar lugar/payload/transferência, falha de prova ou capacidade; usar automático conscientemente |
| E0707 | Layout explícito incompatível/não demonstrado | Informar tipo, membro e restrição; considerar canônica se suportada |
| E0708 | Possível falha não reconhecida sob tratamento explícito | Listar códigos e operações, API opcional para a condição prevista, explicitar propagação ou tratar conforme contrato |
| E0709 | Transformação de otimização estrita não atendida | Mostrar obrigação/permissão, ausência de corpo/prova; escolher preferência ou evitar quando adequado |

Preservar outros códigos existentes (por exemplo E0203 para identificador não NFC; gramática/estrutura 02 para lista vazia ou detalhar em local inválido; E0304 para literal fora da largura requerida; E0505/E0507 para seleção da chamada; E0610/anteriores para construção/vidas lógicas inválidas; demais E/F normativos). O oráculo recebe descritores pós-sintaxe, portanto E0702 de lista vazia no adaptador não substitui a rejeição sintática no compilador. Uma escolha de memória/alocação incapaz de cumprir regra não é falha tardia F para contornar exigência: é erro estático documentado. Ordem final de diagnósticos quando uma fonte tem violações múltiplas e formatação de span ficam para 10; não deixar nenhuma passar despercebida.

~~~tata
detalhar(otimização = nenhuma, otimização.verificações = eliminar_com_prova):
    passar
~~~

Mensagem desejada (exemplo, não saída do compilador):
~~~text
TATA-E0704: configurações de detalhamento incompatíveis.
"nenhuma" proíbe elisão opcional de verificações; "eliminar_com_prova" a exige quando provada.
Altere uma das escolhas. Por exemplo, use "manter" para conservar as verificações.
~~~

~~~tata
detalhar(tipos.inteiro = inteiro8):
    quantidade = 128
~~~

Diagnóstico esperado TATA-E0304 com indicação de faixa -128..127, origem da política, e possível anotação direta inteiro16/32/64 (conforme intenção), não modificação automática. Não sugerir desligar checagens.

~~~tata
detalhar(erros.tratamento = explícito):
    linha = ler()
    mostrar(linha)
~~~

Diagnósticos esperados E0708 nas falhas externas não reconhecidas (F0401–F0404 pertinentes a cada chamada, conforme análise). A sugestão não deve declarar que ler_opcional elimina F0402/F0403 nem que mostrar é infalível.

### S07.13. Critérios de aceitação e conformidade a preparar

Os critérios abaixo são requisitos para a implementação da Tatá, não declaração de que já existe compilador. Devem compor MET-09/10/11 e suite 10:
- Gramática única: reconhecer exemplos com parser normativo, rejeitar formas inválidas, UCD 16 e posições corretas. Testar aliases, Unicode NFC/UTF-8, texto exato, cabeçalho não executado, colisão de nomes, duplicatas, permutações, conflitos efetivos mesmo inalcançáveis. Nenhuma palavra-chave adicional.
- Escopo/precedência: P0/perfil, heranças, resets, restauração após blocos e irmãos, loop e retorno; mesmo arquivo importado/cliente/perfil diferente não retipa corpo de definição, inclusive genérico e OO. Verificar guardas/limites e proveniência após incorporação.
- Elaboração: cada domínio numérico e mínimo/máximo/vizinhos, contexto/operando, operações e overflow, decimal RNE/zero negativo, conversões, valores opcionais, listas/mapas/tuplas/registro genérico, sobrecargas e limites nominais. Default sem regressão das etapas 03–06. Anotação exigida com diagnóstico na nova declaração.
- Equivalência: pares oficiais simples/detalhados com mesmo significado lógico (projeções correspondentes de operações e programa inteiro com CFG/escopos iguais), IR semântica canônica igual, uma só semântica; diferenças deliberadas (tipo, fato de escopo/vida, alvo, ordem, falha) distinguíveis. 100% dos pares de conformidade aprovados (MET-11). Adicionar comparações de execução nativa observável e riscos de falha/caminhos de limpeza quando compilador existir. Não usar só hash ou comparar apenas saída final ignorando efeitos/falhas.
- Segurança física: testes de escape da pilha/vida prolongada, ciclos/aliases, estruturas parcialmente inicializadas, mover com origem observada em ramo/falha, reserva invalidada por alias, cópia lógica inclusive referências, alinhamento/overflow de offsets, tag ausente, layout genérico e ABI/retorno de região; verificações com/sem prova, efeitos ordenados (incluindo I/O, falhas e limpezas), inlining com obrigações conflitantes. Sob condição ilegal rejeitar ou preservar guarda devida; testar sanitizers/verificadores/fuzzing de frontend e runtime em 08/10 e implementação, Windows x64 real.
- Relatórios: conferir estados contra artefato/plano real; não confundir preferir com exigir; relatório determinístico, ids/origens/resets, não_aplicável, motivos/evidências, falhas e conversões selecionadas; rejeição não gera aprovação/completude falsa. Inspeção offline sem executar código. Nenhuma decisão estrita pendente em binário aceito.
- Metas de 01 (tempo, memória, tamanho, desempenho próximo de C/C++, overhead): preparar workloads reproduzíveis e comparação entre automático/equivalente detalhado/coberturas de otimização e C/C++ com semântica e checagens equivalentes. Separar diferença de largura/representação de diferença de correção; medir também efeito de guardas e adaptações. Não concluir que compacta ou velocidade melhora sempre. Medir no mesmo alvo/hardware/toolchain/configuração com critérios das Etapas 01 e 08. Não excluir verificações da Tatá para se aproximar de benchmark que possui operações indefinidas.

São independentes do catálogo a validação de fallbacks automáticos corretos e a satisfação de cada restrição explícita. Aumentar segurança por uma análise conservadora que rejeite pedido estrito sem prova é aceitável como política, mas o projeto poderá não atingir requisito de desempenho/usabilidade — registrar lacuna e resolver em 08/10, em vez de anunciar implementação total.


---

## S08 — Memória, falhas, ABI, segurança e desempenho

**Origem:** Tata_Etapa_08_Memoria_Seguranca_Desempenho_v0.8.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S08.1. Continuidade e definição de escopo

Esta etapa fecha as pendências normativas de propriedade, vida, armazenamento, identidade, representação dinâmica, ciclo, falhas e limpezas das etapas 01–07. Também define o protocolo comparativo para as metas MET-01–11. Toda decisão de implementação aqui é contrato para o futuro compilador, não evidência de que esse compilador já existe.

Preservar TATA-SPEC-01–07 e DEC-01–150, bem como os arquivos históricos e seus hashes. A arquitetura DEC-05/06 (Rust no compilador, uma Tatá IR semântica, LLVM/LLD, Windows x64 e binário nativo) permanece. Não adotar uma VM, segundo backend, runtime obrigatório de outra linguagem, conjunto novo de dependências ou modo inseguro. Unicode 16.0.0 e .tata continuam; dependências de teste não são dependências do programa Tatá.

**Extensão deliberada e autorizada pelo escopo de 08:** TATA-GRAM-08 v0.8.0 acrescenta produções para tentar/capturar/finalmente/lançar, as quatro reservas léxicas que DEC-15–30 deixaram para revisão nesta etapa. Não liberar/renomear esses termos nem alterar a gramática das construções anteriores. O novo tipo predefinido falha integra a família tipada por valor (seção 8); é um nome protegido não palavra-chave, justificado pela necessidade de reconhecer/tratar uma falha sem parsing de texto. A inclusão é aditiva na especificação pré-release; nomes homônimos de usuário que um protótipo antigo aceitasse no ambiente protegido precisarão ser renomeados. Nenhum exemplo anterior identificado depende dessa redefinição. Gramática v0.2.0 e suas suítes são preservadas como registros, e a extensão será consolidada na Etapa 10.

#### S08.1.1 Invariantes

- Separar o tipo lógico e o armazenamento físico. Semântica por valor e por referência nominal de 03/06 não mudam. Ausência continua etiqueta discriminada, não referência nula de classe.
- Sem ponteiros brutos, aritmética de ponteiros, desalocação manual, escrita de padding, FFI insegura, referências pendentes, acesso não inicializado e remoção de checagens sem prova. Falha F de uma condição verificada não é corrupção de memória.
- Nenhuma execução precisa chamar função do usuário na liberação de memória. Não há destrutores/finalizadores de autor nem ressurreição de objeto na primeira versão. Recursos exclusivos de operação interna são limpos deterministicamente; APIs de recursos externos serão delimitadas em 09.
- A aquisição de valor ocorre na posição de avaliação especificada. Somente transformação comprovadamente equivalente pode omitir cópia, retenção, guarda ou alocação. Não mudar ordem/falha/identidade para obter desempenho.
- Programas de usuário são sequenciais em 1.0; não supor atomicidade global da API do SO, mas manter invariantes de runtime em sua thread de execução. Concorrência futura é projeto, não recurso ativado.
- Distinguir falhas recuperáveis de dados/operadores/I/O, exaustão controlada e defeito do sistema confiável. Não converter uma violação de memória real em exceção Tatá capturável. Correção do compilador/runtime continua requisito de implementação; nenhuma especificação, teste finito ou sanitizer isolado prova ausência de vulnerabilidade.

### S08.2. Avaliação e decisão sobre o gerenciamento

| Estratégia avaliada | Vantagem potencial | Limite no contrato Tatá | Decisão |
|---|---|---|---|
| malloc/free expostos | Controle direto da alocação | Uso após liberar, dupla liberação, complexidade para iniciantes; impede perfil seguro uniforme | Não expor |
| Propriedade linear/empréstimos exigidos na superfície | Custo previsível e análise estática poderosa | Introduziria restrições/sintaxe de movimento observável incompatíveis com cópia de valor e aliases/OO já aprovados | Aplicar propriedade/empréstimo inferidos na IR, não linguagem linear de usuário |
| Arenas/regiões exclusivas | Liberação em bloco, custo baixo | Vida de objetos compartilhados pode superar região; arenas não resolvem ciclos arbitrários que sobrevivem/saem de sua região | Permitidas como otimização interna provada; não modelo único |
| Contagem automática de referências (ARC/RC) sem coleta | Liberação imediata de muitos grafos acíclicos, não exige mapa global de raízes móveis | Ciclos podem manter contadores positivos apesar de inacessíveis | Base de compartilhamento, não suficiente sozinha |
| Rastreamento global/geracional/móvel obrigatório | Pode recuperar ciclos e gerir muitos objetos | Mais infraestrutura, raízes, pausas/metadata e custo para programas sem necessidade; nenhuma garantia de ser sempre pior ou melhor que RC | Não obrigatório no núcleo; não copiar VM/GC .NET |
| Propriedade direta + RC + coleta de ciclos seletiva | Usa registradores/pilha/posse exclusiva quando seguro; suporta grafos compartilhados e ciclos | Custo por retenção/liberação, metadados, prova de escapes e possíveis pausas de varredura | **Selecionada** |

Referências técnicas consultadas: ver seção 16. Exemplos de ciclos de RC apresentados na documentação Rust e a literatura de coleta de ciclos motivam a avaliação; o coletor da Tatá abaixo é um algoritmo síncrono próprio deste recorte, com saldo de referências e varredura de nós rastreáveis, não uma implementação do algoritmo concorrente publicado. A GC geracional da .NET ilustra uma estratégia alternativa, não uma fonte de resultados de velocidade. Nenhum benchmark externo é transplantado como resultado da Tatá.

#### S08.2.1 Modelo por categoria

| Categoria lógica | Posse/duração de referência | Estratégia inicial |
|---|---|---|
| Inteiros, decimais, booleano, caractere | Valor direto, sem identidade de objeto | SSA/registrador ou slot automático; sem RC |
| Tupla, registro, opcional, intervalo | Valor; componentes ativos determinam recursos | Inline de layout conhecido (handles componentes quando necessário); limpar somente ativos |
| texto | Valor imutável UTF-8 | Descritor imortal para literais/estáticos; handle gerenciado de backing imutável para dinâmico; compartilhar |
| lista[T], dicionário[K,V] | Valor lógico independente | Backing contíguo gerenciado, RC e cópia sob escrita (COW); transferência provada, copy estrita possível |
| Classe, interface | Referência controlada não nula, identidade | Instância não móvel, RC; aliases observam a mesma instância; coleta de ciclos quando necessária |
| falha | Valor imutável com metadados e texto de mensagem | Pacote fixo; sem alocação dedicada de objeto de exceção |
| Recurso exclusivo interno | Um proprietário/cleanup devido | Posse exclusiva, transferência e liberação determinística, não é handle duplicável de usuário |

A classificação do tipo não obriga uma alocação: constantes inline/estáticas, slots/temporários elimináveis, objetos locais não escapantes e chamadas incorporadas só mudam plano quando equivalentes. Por exemplo, um programa numérico sem handles não deve ligar contagem de referências nem inicializar coletor.

### S08.3. Propriedade, vida e segurança de lugares

#### S08.3.1 Estados de recurso na IR

Cada posição lógica possui tipo, id de vínculo/campo/elemento e estado de inicialização. No planejamento distinguem-se:

- valor direto sem recurso;
- proprietário único de slot ou recurso interno, com uma obrigação de descartar;
- handle forte a backing/instância válida; cada ocorrência ativa constitui uma aquisição lógica (inclusive repetida em dois campos);
- empréstimo interno ancorado em proprietário/pin que vive por todo acesso; não é valor armazenável de fonte, não cria alias livre;
- valor temporário ainda não publicado com máscara/prefixo de componentes ativos;
- posição não inicializada/inativa (também temporário consumido fisicamente). Não desreferenciar nem descartar como valor;
- posição encerrada. Nenhuma operação posterior pode acessar seu recurso.

Vínculos de fonte preservam DEC-39/46: o autor não observa um valor movido/inválido. Transferir representação só se a análise de liveness (todos os caminhos normais, falhas, capturas/finalizações, backedges e aliases) provar que observações da origem permanecem corretas. Não alterar seu tipo nem expor "estado após mover". Para uma referência de classe, transferir a ocorrência do handle não transfere unicidade da identidade. Para agregados, transferir somente estados ativos e atualizar máscara de origem/destino atomicamente na IR.

**Invariante de contagem:** para nó gerenciado não imortal, rc igual ao número de ocorrências fortes ativas em raízes externas e slots de nós gerenciados. Raízes incluem parâmetros adquiridos, temporários/resultado pendente, valores em slots inline ou dinâmicos exclusivos, pins de operação/reserva, snapshots, pacotes de falha ativos, referências em nós de pilha/pendentes excluídos da varredura. Um empréstimo sem incremento não substitui uma raiz: é válido enquanto uma cadeia de raízes fortes ancoradas é mantida, sem mutação que invalide o acesso. Staging que prepara retenções precisa representar e contar cada aquisição antes de ponto seguro.

Reter antes de publicar cópia/armazenar nova referência, verificando toda soma necessária (inclusive múltiplas ocorrências no mesmo lote); liberar o anterior somente após commit, para alias/self-assignment. Em plano transacional pode-se usar transferência/compensação comprovada sem incremento artificial; nunca diminuir contador de uma origem ainda necessária. Contador natural64 não envolve módulo; incremento não representável é F0803 antes de alteração irreversível. Nó imortal tem flag própria, rc de referência 0 e não é incrementado/liberado. Zero em nó não imortal significa entrada de descarte, não ponto seguro. Não permitir operações de usuário observarem endereço, contador ou flag de imortalidade.

#### S08.3.2 Limpezas explícitas e fluxo

Cada escopo lógico registra ordem de aquisições e respectivas máscaras. Descartar somente recursos ativos, em ordem inversa de aquisição de slots vivos do escopo; substituição descarta o anterior após commit, e temporários da instrução terminam no ponto lógico correspondente. Sequências de descarte internas de compostos seguem ordem inversa de inicialização (campos/elementos ativos; não ler padding ou payload ausente). Recursos exclusivos não copiáveis internos têm função de liberação auditada que não aloca, não lança falhas recuperáveis, não chama usuário e não adquire novamente o recurso; sem destructors definidos pelo usuário.

Conservar ordem semântica de limpeza e de efeitos externos definidos. Para liberação de grafos de memória, sem callback observável, a ordem física de liberação de nós pode diferir daquela lógica se segura. Descarte por zero usa fila intrusiva para nós rastreáveis (seção 5); não recursão de grafo arbitrária na pilha nativa. Descritores de composição enumeram seletores ativos com profundidade inline finita verificada, código/iteração limitada pelos layouts; não usar visita recursiva não limitada por classe/referência.

O compilador constrói em Tatá IR arestas normais e de falha para cada aquisição/call, juntamente com slots de saída. Todo retorno, parar, continuar, lançamento, exceção capturável e falha de recurso controlada passa pelas limpezas obrigatórias apropriadas. O valor de retorno/saída já adquirido fica raiz até transferir ou descartar (por exemplo se finalmente falhar). Destino de continuar/parar permanece laço/escolha conforme DEC-63/64. Uma reserva ou pin tem limpeza própria em todas as saídas. No encontro de CFG, análise must de inicialização (interseção das arestas alcançáveis), estados de move/borrow/prova conservadores e máscaras reais por caminho; não descartar recurso só porque não pertence à interseção (pode estar ativo em uma rota real).

Falhas de alocação/contagem interrompem operação antes de commit e desencadeiam limpezas dos temporários já adquiridos. Efeitos independentes já concluídos, como saída parcial de mostrar e mutações independentes durante RHS, **não** são revertidos. Nem copiar/lançar nem o coletor são transações gerais de efeitos do usuário.

#### S08.3.3 Valores compartilhados: cópia sob escrita

COW (copy-on-write) em lista/mapa observa exatamente DEC-46. Copiar handle de backing pode incrementar rc e compartilhar enquanto nenhuma escrita altera o valor lógico do outro proprietário. texto é imutável. Variáveis de classe preservam identidade (sem COW de instância). Uma cópia lógica de agregado que contém referência de classe duplica aquisição da mesma identidade.

~~~tata
a = [10, 20, 30]
b = a
b[0] = 99
mostrar(a, b)
~~~

Saída lógica esperada: [10, 20, 30] e [99, 20, 30]. Não implica layout exato nem uma contagem medida de alocações. Se provada exclusividade de origem, planner pode transferir ou eliminar o compartilhamento, mantendo valores.

Algoritmo de mutação:
1. Resolver e reservar lugar lógico conforme 3.4. Capturar/adquirir receptor e valor anterior quando a operação exige, avaliar seletores/RHS exatamente uma vez.
2. Verificar tipos, índice, chave e resultado, efeitos conflitantes e limites de capacidade. Preparar valor novo já ativo. Uma verificação de rc=1 só é suficiente para exclusividade do backing se a análise também não mantém observadores/empréstimos que serão invalidados, nó não é imortal, mutação pertence àquele lugar lógico e nenhum efeito intermediário pode mudar as premissas. Aliases de objeto que apontam ao MESMO campo representam o mesmo proprietário lógico, não dois valores independentes.
3. Se backing compartilhado ou não substituível em segurança, preparar novo backing (alocar, enumerar/copiar componentes ativos, reter handles/transferir somente por prova). Para mutação profunda de caminho a[índice].campo/... destacar as partes por valor compartilhadas ao longo do caminho; aquisição de subvalor antes de alterar ancestral garante snapshot da origem. Quando atravessa referência de classe, a instância identificada é a raiz distinta: não cloná-la. Não criar ciclo apenas por reaproveitar backbone de valor que a semântica define como cópia finita de um valor anterior.
4. Todas as operações potencialmente falíveis de preparação terminam antes do commit. Revalidar a reserva/fatos de layout, fazer commit sem chamada de usuário, falha ou coleta no meio das trocas de handles/flags. Retirar máscara antiga, instalar nova, transferir aquisição, descartar anterior. Na falha, descartar apenas valores de preparo, conservar a atualização ainda não iniciada (sem desfazer efeitos independentes do RHS).
5. Resolver acesso novamente a partir do lugar estável e de offsets/índices verificados, sem ponteiro de elemento sobrevivendo a mutação de backing. Encerrar a reserva. Se otimização prova que in-place e sem nova aquisição de risco são seguros, usar essa forma.

Cópia estrita memória.transferência=copiar em aquisição elegível: preparar representação própria dos backings mutáveis por valor que seriam compartilhados com origem, recursivamente nos componentes de valor; não duplicar instâncias de referência nem copiar texto imutável por princípio. Compartilhamento interno apenas quando não contradiz a exigência de independência da origem e as regras de valor. Tipos de valor recursivos por coleção produzem valores finitos; o algoritmo deve ser iterativo/bounded, sem seguir campos através de uma referência de classe para "clonar" o grafo. Limites e falha transacional se não houver capacidade. memória.transferência=mover exige transferência real ou eliminação provada permitida por 07, não nova cópia para fingir movimento. Sem prova, E0706.

Para iteração de para com snapshot lógico de DEC-67, adquirir sequência/mapa/texto uma vez na entrada, reter backing imutável/COW, cursor em posição lógica. A alteração da fonte pode descolar backing preservando sequência/ordem do snapshot. Se elementos são referências, snapshot retém quais objetos, não estado congelado dos campos. Não usar ponteiro cru para elemento após uma chamada. Liberação do snapshot em todas as saídas, inclusive parar/continuar/falhas e finally.

~~~tata
a = [1, 2, 3]
para item em a:
    a.adicionar(item)
mostrar(a)
~~~

Resultado lógico esperado: seis elementos 1, 2, 3, 1, 2, 3. A iteração não se prolonga sobre os itens adicionados. Nenhum teste nativo de fonte Tatá foi executado aqui.

#### S08.3.4 Reserva de lugar estável

Implementar DEC-60/122 por identidades de lugares, não endereços de elementos. Chave da raiz: vínculo lógico + ativação, ou identidade viva do objeto + campo declarado. Um campo acessado via outro alias/visão tem a mesma chave. Caminho tem seletores tipados (campo, índice matemático, chave por valor canônico), não uma cadeia de ponteiros crus. Reter a identidade de objeto capturada, inclusive se o vínculo de referência original for reatribuído; não confundir essa reatribuição com modificar o campo. Ao atravessar referência, nova raiz lógica do objeto capturado; só manter proteções de prefixos que ainda são necessárias conforme DEC-122. Para chaves texto/copostas admitidas, adquirir cópia lógica estável; hash não define identidade do lugar diante de colisão.

Registro de reserva em temporário da operação, com id/token exclusivo, raiz, seletores resolvidos, modo de proteção de prefixo durante resolução ou destino resolvido, e pins ativos; descobrir conflito contra reservas outras antes da mutação. Se prova estática suficiente, armazenamento/consulta dinâmica podem ser omitidos sem mudar regra de F0407; sem prova, mecanismo dinâmico obrigatório. Não usar lock global de toda coleção como semântica: distinta alteração que preserva lugar é permitida.

| Mutação durante reserva | Regra ilustrativa |
|---|---|
| Substituir o próprio lugar ou um ancestral pertinente | Conflito F0407 |
| Alterar sublugar dentro do destino COMPLETO reservado | Conflito (parte de valor que está sendo adquirida/substituída/reservada) |
| Alterar campo/índice/chave irmã de valor que não invalida caminho | Permitida |
| Adicionar item ao fim com índice existente já reservado | Permitida se apenas preserva indices e o destino não é a coleção inteira; realocação física não invalida identidade lógica |
| Remover posição i de lista com índice j reservado | Conflito se i <= j (remove/desloca posição); se i > j não invalida |
| Inserir/remover/atualizar chave de mapa | Conflito se atinge chave reservada ou destino agregado inteiro; rehash de chaves distintas não invalida |
| Resolver próximo seletor após proteger prefixo mas sem destino filho conhecido | Proteger caminho já resolvido contra rebind/remapeamento; alterações internas que não invalidam prefixo são permitidas; conferir seletor no estado corrente ao terminar avaliação |
| Atualização do commit com token próprio | Ignorar somente a proteção própria necessária ao commit, não reservas de outras operações/aliases |

Mutação estrutural (adicionar/remover_em/remover de mapa) é modelada por sua alteração de índices/chaves, além de crescimento físico; se chamada é uma mutação de coleção inteira reservada pelo próprio receptor durante avaliação de argumentos, essa reserva também vale conforme 04. Uma reserva de prefixo em resolução não congela dados inteiros, mas guarda identidade e seletores já determinados. Verificar tipo do lugar, índice/chave e mutabilidade antes de lado direito conforme 04; consulta opcional de índice não concede escrita fora de faixa. Para uma operação composta sobre chave ausente, F0307 antes de RHS; simples pode inserir. Para conflito de alias dinâmico, falhar F0407 antes de invalidar lugar, sem modificar destino pela escrita conflitante.

~~~tata
classe Contador:
    público n: inteiro = 0
    público função alterar() -> inteiro:
        este.n = 9
        retornar 1
a = Contador()
tentar:
    a.n += a.alterar()
capturar erro:
    mostrar(erro.código)
~~~

Se a chamada tentar escrever n durante a reserva da atribuição externa: F0407, capturável. Não houve escrita que torne memória inválida. Não executar o RHS de novo. O caso requer análise e guardas reais da implementação; nos oráculos de 08 foi validado o conflito de descritores.

### S08.4. Armazenamento, alocador, layout e ABI de dados

Todos os tamanhos seguintes são **layout canônico calculado**, não medições nem ABI pública congelada de bibliotecas externas. Alvo x64 little-endian, alinhamento máximo canônico de valores da Tatá nesta etapa 8 bytes (compacto fixo conforme 07 com alinhamento físico 1). Instruções nativas respeitam alinhamento real e requisitos da ABI Windows. Nenhuma serialização pública por memcpy de layout ou acesso a padding.

#### S08.4.1 Limites e aritmética de tamanho

Comprimentos lógicos natural64 conforme 03, mas toda capacidade física, stride, offset, multiplicação, soma, arredondamento para alinhamento e byte count de uma alocação deve estar em 0..2^63−1 (MAX_BLOCO) e ser convertível à API do alvo. Essa cota evita cálculos de diferença de ptrdiff/offset fora do domínio conservador; o SO pode recusar muito antes. Rejeitar tamanho/contador/limite impossível antes de usar endereço ou converter/truncar: F0803 para limite de representação/recurso em execução (E se layout/tipo estaticamente impossível); F0801 para solicitação válida recusada pelo alocador. Não redefinir overflow de expressão de usuário (F0301) como tamanho interno. Para alinhar n ao múltiplo a, adicionar (-n mod a) em aritmética verificada, inclusive multiplicação de capacidade e prefixos; tamanho de tipo vazio não armazenável; slots tipo marcador vazio 1B já definidos.

#### S08.4.2 Alocador inicial e dados estáticos

Selecionar um único adaptador de heap para Windows: API Win32 de heap do processo (GetProcessHeap/HeapAlloc/HeapFree), flags 0 na forma inicial, sem HEAP_GENERATE_EXCEPTIONS, sem HEAP_NO_SERIALIZE no heap do processo, sem supor zerado. O contrato documentado da API e alinhamento precisam ser verificados no alvo real; falha de HeapAlloc é tratada explicitamente. Não oferecer realloc que torna ponteiro antigo inválido durante operação falível: usar preparar/commit/liberar, refinável apenas com prova e capacidade. Nenhuma dependência privada de alocador externo em 1.0; especialização futura somente após medir. As DLLs do SO usadas pelo executável são contabilizadas conforme DEC-10/11. Não exigir o runtime C++/Rust instalado pelo usuário. Implementação nativa preferencial do runtime próprio em Rust e pequenos adaptadores auditados (incluindo fronteiras unsafe inevitáveis com o SO); validar estratégia de linking/CRT/import libs em 09 e plano do compilador, não prometer distribuição já pronta.

Dados de texto literal/constantes imutáveis e backing vazio por tipo podem entrar em seção estática imortal. Não guardar referência a objeto de heap em nó imortal; componentes de valores constantes são dados estáticos/inline, referências estáticas de texto imortal, sem campos de classe ou recurso exclusivo. Lista/mapa vazio imortal nunca mutado: nova coleção ao escrever. Um programa que usa só texto estático e saída pode evitar heap Tatá de valores (a implementação ainda pode precisar de buffers de console auditados, não prometer zero alocação do SO).

#### S08.4.3 Handles e cabeçalhos internos

Handle controlado é REPRESENTAÇÃO interna, não tipo ponteiro de usuário. Referências não móveis em armazenamento gerenciado enquanto vivas; igualdade de classe/interface é identidade válida, não bytes/pointer cast; representação por ponteiro interno até CabeçalhoBase é suficiente (reuso de endereço somente após inexistência de observações válidas da identidade anterior). Pins/raízes protegem vida de trabalho e reserva; não expor endereço à linguagem.

**CabeçalhoBase** a partir do próprio handle (24 bytes, alinhamento 8):

| Offset (bytes) | Campo | Largura |
|---:|---|---:|
| 0 | rc (natural64, imortais usam flag) | 8 |
| 8 | endereço interno de descritor concreto imutável | 8 |
| 16 | flags internas (armazenamento, publicado/pendente/em descarte/condenado, rastreável, marca, etc.) | 4 |
| 20 | reservado inicializado 0 (nunca dado de usuário) | 4 |

Flags e descritores são criados pelo sistema confiável, não por dados lidos ou preenchimento de objeto. Identificar alocação heap/pilha/imortal; ponteiro não nulo, tipo/layout esperado, estado e época de vida seguros segundo prova. Descritor inclui tamanho/offsets, layout dos campos, função/descrição de enumeração e limpeza dos handles ativos, tipo dinâmico, mapa de ancestrais/interfaces, slots de método e custo de frame dos alvos. Todas as tabelas e slots validados; sem execução de endereço arbitrário por autor.

**Prefixo de coleta** de heap rastreável (32 bytes, PRECEDE CabeçalhoBase): anterior e próximo da lista intrusiva (8B cada), saldo de RC temporário (8B), próximo de fila de trabalho (8B). Marcação no conjunto de flags do base. Nó em heap com potencial de handles em componentes ativos (inclusive falha/mensagem, opções e registros) tem prefixo; folha com nenhum handle de propriedade não precisa. Nó de pilha não tem prefixo de heap; nó imortal também não. Pendente de heap rastreável já reservou prefixo mas só entra na lista ao publicar; sua máscara está no preparo/frame. Descritor e flag verificados determinam endereço original (base ou base−32) e tamanho; nenhuma subtração fora do bloco é admissível. O handle aponta sempre ao base, logo offsets de campos/coleções desde handle não mudam por prefixo. Essa escolha evita bug em herança: base folha e derivada rastreável devem ter mesmos offsets de campos de base. Layout absoluto da alocação inclui prefixo quando presente.

**Valores canônicos** além dos escalares e regras de 03:

| Tipo | Tamanho/alinhamento (B) | Representação |
|---|---|---|
| texto, lista[T], dicionário[K,V] | 8 / 8 | handle controlado do backing |
| classe concreta ou abstrata vista de classe | 8 / 8 | handle de instância não nulo |
| interface concreta | 16 / 8 | handle de instância + referência interna à tabela de vista válida (metadata não proprietária) |
| opcional[texto] ou opcional[classe] | 16 / 8 | tag 1B, alinhamento, handle ativo se presente |
| opcional[interface] | 24 / 8 | tag e vista de 16B |
| falha | 32 / 8 | pacote canônico, seção 8 |
| intervalo[T] | 24 / 8 para largura de T <=4 B; 32 / 8 para T de 8 B | início T, fim T, magnitude natural64 do passo, flag negativo booleano, padding final; magnitude não zero |
| registro/tupla/opcional recursivos | tamanho calculado por ordem/alinhamento DEC-48 | componentes concretos, handles quebram dependência inline, marcador vazio 1B |

Para intervalo, representar magnitude de signed mínimo matematicamente, sem negá-lo no próprio tipo e causar overflow. Avanço/contagem conforme DEC-66/67, sem produzir sucessor fora de faixa. Para interface, reter/soltar somente o handle de objeto; metadata estática da vista não possui RC. Igualdade compara identidade de objeto, não escolha de tabela; nenhuma construção/reinterpretação de vista sem relação nominal de 06.

Classe: campos de cada classe em ordem de declaração após base; bloco de campos de ancestral inclui seu padding final para múltiplo de 8, preservar offsets de todos os ancestrais. Cabeçalho é único por instância (não repetir cabeçalho por classe/base/visão). Payload não inclui slot de constante estática. Construir a identidade concreta uma vez, embargar métodos/uso pendente; tabela/descritor dinâmico válidos depois de publicação. Acesso por base é a offset canônico desde handle; não recalcular deslocamento pelo tipo aparente de forma diferente. Genéricos concretizar tipos antes, detectar dependências inline/ciclos tamanho DEC-87/123. Exemplo de Base com booleano e inteiro64: offsets 24 e 32 desde handle, tamanho desde handle 40; Derivada com texto depois em offset 40, tamanho desde handle 48; alocação heap rastreável de Derivada = 32 + 48 = 80 B (sem overhead do alocador). A Base sem referências = 40 B, folha. Isso é cálculo, não memória medida.

#### S08.4.4 Backings de texto, lista e mapa

* Texto: do base, comprimento em bytes + comprimento em escalares (natural64 cada) nos offsets 24 e 32; payload inicia 40, bytes UTF-8 válidos, imutáveis, length explícito sem terminador obrigatório/NUL especial. Tamanho de pedido round8(40+bytes); 5 bytes de Tatá (4 escalares) pedem 48B, sem custo de allocator. Para ler/IO validar sequências, entrada UTF-16 de console convertida com regras de 04; não substituir bytes inválidos silenciosamente, não indexar por byte quando espera escalar. Índice de texto pode percorrer UTF-8 até posição; cálculo de tamanho/cópia checked. Texto estático também tem descritor e contagens conhecidas.
* Lista: após base, len e capacidade natural64 (offsets 24 e 32). Início de elementos roundA(T)(40) desde handle; stride roundA(T)(size(T)); pedido round8(prefixo+offset_payload+capacidade*stride). 0 <= len <= cap; somente [0,len) ativo. Ao crescer, capacidade inicial 4 (ou quantidade literal conhecida maior) e preferir duplicação geométrica até cap suficiente respeitando MAX_BLOCO e limites; se duplicação não couber mas pedido mínimo válido, usar capacidade suficiente calculada, sem truncar. Inicialização/crescimento/remoção usam máscara/prefixo; remoção preserva ordem e retorna valor adquirido, sem duplicar descarte. Vetor de escalares contíguo, sem boxes por elemento. 4 inteiro32 em backing heap folha = 56B, incluindo 40B de cabeçalho e 16B payload; 4 handles de 8B em backing heap rastreável = 104B (inclui prefixo). O handle no vínculo/allocator não incluídos.
* Dicionário: após base, cinco natural64: ativos, usados (slots históricos da ordem até o fim), cap_entradas, cap_baldes, baldes_ocupados (vivos mais tumbas). Header desde handle 64B. Bloco contíguo de entradas na ordem de inserção + tabela de baldes, com offsets/stride checked. Entrada: tag ativo 1B em início; campo hash natural64 no offset 8; chave começa roundA(K)(16), valor roundA(V)(offset_chave+size(K)); stride round8(fim_valor). Ativa só quando K,V inicializados; se removida, tag inativa e payload não ativo. slots usados <= cap_entradas; cap_entradas=floor(3*cap_baldes/4) na implementação inicial, cap_baldes potência de dois >=8 para bloco dinâmico, máximo calculado; mapa vazio imortal cap=0, cabeçalho 64B. Balde natural64: 0 vazio, MAX_U64 tumba, restante índice de entrada ativo +1 (limites excluem sentinelas). Baldes começam após cap_entradas*stride, alinhados 8. Para 6 entradas de pares inteiro32, 8 baldes e sem handles: entrada 24B, cabeçalho 64B, tabela 64B, total 272B; incluir prefixo 32B se rastreável. Mudar tipo de chave/valor muda layout; não alegar "mapa sempre ocupa 272B".
* Sondagem linear por hash & máscara e até cap_baldes inspeções (< cap pelo fator de carga normal). Buscar comparação de chave canônica após hash; colisão não é igualdade. Tumbas permitem procurar até vazio; reutilizar balde antigo se seguro mas inserir nova entrada no FIM da ordem. Atualizar existente preserva índice/order; remover marca inativo e balde tumba, devolve opcional com valor adquirido; não ler chave removida ou tombstone como K. Quando usados atingem capacidade ou ocupação de baldes excederia 3/4, preparar novo backing/rehash que mantém somente entradas vivas na mesma ordem (compactar tumbas, dobrar cap_baldes se vivos+1 exigirem; verificar capacidade e todas aquisições; commit seguro). Nunca percurso sem limite ou crescimento de índices por overflow. Iteração pula inativos e usa snapshot lógico. Igualdade de mapas continua ignorando ordem, não compara lista de baldes/hash.
* Hash interna inicial: SipHash-2-4 com chave de 128 bits por processo obtida localmente via BCryptGenRandom (BCRYPT_USE_SYSTEM_PREFERRED_RNG), lazy quando primeiro mapa não vazio necessita hash; usar versão/implementação auditada e vetores oficiais antes de release. Não usar hash como MAC exposto, senha ou garantia de pior caso constante. Entrada canônica do hash: representação matemática do tipo de chave fixo (inteiros em largura canônica little-endian, booleano 0/1, caractere escalar u32, texto bytes UTF-8 com length explícito), sem padding/NFC de dados. Igualdade confirmada por valor; hash colisões não comprometem memória. Semente não influencia ordem lógica, resultado ou semântica; benchmark pode usar semente de laboratório controlada nos três programas, sem modo inseguro de usuário. Falha de obtenção da chave RNG antes de operação que precisa dela é F0806 recuperável, sem fallback previsível secreto nem mutação parcial. Não há internet obrigatória nem dependência externa de biblioteca de hash. Testar colisão total e entradas hostis; tempo O(n) no pior caso continua risco de custo, não chamar a tabela invulnerável a DoS.

Tabelas/layouts podem ter otimizações internas provadas (padrão canônico de 07; buffers retornados/ABI canônicos). Compactação só para conjunto fixo de 07; falha, texto, lista/mapa, interface, classe e intervalo não adquirem layout compacto por conter handles/forma não permitida. `dados.representação = canônica` agora tem layout definido para agregados dinâmicos de 1.0. Adaptadores explícitos entre layout compacto e canônico carregam só componentes ativos com loads apropriados/alignment 1 onde válido, cópia segura a slot alinhado, transferem handles conforme contrato; não reinterpretam padding ou acessam payload ausente. Respeitar ABI e restrições por origem, sem alterar layout de campo/elemento nominal ou referência.

#### S08.4.5 Pilha, limites de frame e políticas de 07

**Contrato de referência Windows x64:** definir orçamentos conservadores iniciais, não valores de capacidade universal do Windows:
- PE main stack reserve 4 MiB, commit inicial alvo 256 KiB; iniciar com limites reais obtidos/validados (GetCurrentThreadStackLimits e SP na ativação conhecida), usar reserva efetiva e reservar margem **pelo menos 256 KiB** para runtime/limpezas/caminho de erro/overhead de ABI e chamadas confiáveis. Orçamento Tatá de frames no máximo 1 MiB, reduzir se limites reais/custos verificados exigirem. Valores são escolhas de engenharia e precisam ser validados/corrigidos com decisão versionada se insuficientes no alvo.
- Cota alinhada de frame materializado e carga atribuída a uma invocação: máximo 64 KiB, contando prologue, spills, locais (inclui alocações de pilha), temporários, área de argumentos/outbound/retorno que pertencem à ativação, e overhead apropriado de chamada. Não usar alloca ilimitado dependente de valor de usuário. Ilhas grandes podem usar slot/backing heap quando política automática aceita.
- Cota de cada função conhecida E(f) é uma MAJORAÇÃO certificada do código de máquina realmente gerado e das chamadas/coisas que sua ativação precisa, sem contar novamente custo de frames cobrados separadamente. Verificar após LLVM/LLD, prolog/unwind/stack probing, variáveis, stubs, inlining e chamadas indiretas. Se falha validação, replanejar convenção/slots em número limitado sem descumprir exigência; senão E0801 ou E0706 aplicável. Não confiar em estimativa da AST ou só em número de locals. Se um recurso de backend de fato não permitir garantir isso, bloqueia aceitação de release (não apagar a regra). Custo de implementação pós-link e prova de helpers são riscos explícitos.
- Antes de entrar em ativação que consome novo frame, caller/entry stub com espaço já contabilizado verifica E(f) <= saldo, com custo do alvo dinâmico provado/tabela. Cobrar antes de atravessar frame, liberar carga APÓS limpeza real da ativação. Se insuficiente, F0802 sem overflow nativo ou entrada de callee; argumentos preparados são descartados por caller. Root/entradas runtime têm cotas próprias e checagem inicial. Call helpers e traceback/embargo de alocação possuem limites conhecidos na margem; não executar código de usuário de finally em falha fatal. Não depender de capturar StackOverflow/SEH ou de uma única guarda por função que rode após prologue grande.
- No Windows x64 respeitar registradores/calling convention, espaço de home/shadow de 32 bytes quando aplicável, alinhamento de pilha 16 e metadados de unwind conforme ABI. Probing de frames maiores exigido pelo alvo (documentação prologue/epilogue). Verificar helper/stack probing e commit, inclusive cenário de SO sem memória para commit: uma falha externa irrecuperável do SO não é retomada de execução Tatá nem promessa de conseguir executar cleanup no contexto de pilha do SO já quebrado.

A alocação de vínculo em pilha é um slot local; seus valores adquiríveis podem sair do frame por cópia/transferência sem escape do ENDEREÇO do slot. Slot dinâmico exclusivo exigido por memória.armazenamento=dinâmica é alocação gerenciada da posição com um proprietário (não nó de backing RC compartilhado); handles ativos nele são raízes externas e não arestas do nó rastreável. Liberação determinística e endereço não exposto. Não confundir memória.armazenamento com memória.alocação de backing; ambas podem incidir e ser diferentes.

**Alocação de backing/instância em pilha:** exigir limite concreto de tamanho/alinhamento/capacidade simultânea e prova de não escape (incluindo todos chamadores possíveis, aliases, retornos e caminhos de falha), vida cobrindo cada handle/pin/empréstimo. Para simplificar verificador inicial, nó de pilha não pode ser alvo de handle forte armazenado em NENHUM backing gerenciado (heap ou pilha), nem estado imortal, retorno/packet capturado que escape, interface/closure que escape, raiz de ativação que sobreviva ou rotação de frame; referência só em raízes/compostos inline locais/temporários e chamadas cuja não fuga e duração são provadas. Nó de pilha pode conter handles para heap e ser considerado raiz externa desses alvos. Não admitir ciclos com pilha ou armazenamento de identidade de pilha em payload gerenciado; automático escolhe heap quando não provado. Em 1.0 essa é restrição de PLANO de alocação em pilha, não de expressão válida automaticamente gerenciada. Permitir alias local se todos terminam antes do frame e zero/drop de nó antes de reutilizar slot; prova de duração aninhada ou recusar. Se alocação nova de valor copiado é exigida em outro site legítimo, não confundir com promoção silenciosa de uma alocação de identidade estrita que escaparia. Incluir capacidade de crescimento própria de cada alocação exigida, sem reservar slot de tamanho inobservado ilimitado.

Casos de aplicação:
- automático: preferir direto/SSA/slot; separar heap apenas quando necessário; escolher backing em pilha somente com prova anterior; se dúvida usar heap gerenciado, sem desativar segurança;
- memória.armazenamento=pilha/dinâmica: obedecer slot materializado; uma nova posição local `para` também; captura implícita de falha é binder de tipo conhecido e seu slot materializado pertence à mesma regra de armazenamento (não constante de compilação);
- memória.alocação=pilha/dinâmica: cumprir alocação de backing atribuída ao site, não internos de rotina de definição externa. Se tamanho/vida/frame/apoio não demonstrados, E0706; sem fallback silencioso. Uma falha de HEAP válida em execução continua F0801 e limpeza, não falsifica atendida;
- copiar/mover conforme 3.3 e DEC-139, canônica/compacta conforme 4.4 e DEC-140–141, nenhuma/guardar/inlining conforme DEC-144–146. As políticas são estáticas e não controlam limites de segurança. Eliminar storage não materializado somente com prova permitida de 07, inclusive sob análise de recursos; `nenhuma` veda elisão opcional, não commit/limpeza. Não prometer que todo pedido sintaticamente válido é realizável.

### S08.5. Coleta de ciclos e liberação sem recursão

#### S08.5.1 Universo da varredura

RC zero de nó não imortal é entrada de descarte, não ponto seguro. Usar fila intrusiva dos nós rastreáveis, enfileirando ao transitar para zero; folha sem sucessores fortes pode ser liberada diretamente. Ao descartar, enumerar slots ativos e diminuir cada ocorrência, não payload ausente/padding. Nó de pilha desativa recursos ao zero, não chama free sobre endereço de pilha; ao reutilizar frame, provar que todos os handles/pins morreram. Pendente usa máscara do preparo. Sem finalizador de usuário/ressurreição, não se recupera identidade em descarte. Limpezas, fila e varredura não podem exigir alocação de heap adicional, inclusive em exaustão.

Universo H = nós vivos de heap PUBLICADOS cujos descritores admitem saída forte (rastreáveis). A lista intrusiva em prefixos não exige alocação auxiliar. Folhas não têm saída forte. Pendentes de construção/estágio e nós de pilha ficam fora de H: pendente possui raiz única de controle e não pode ser alvo de aresta publicada; nó de pilha não é alvo de aresta de backing; aquisições ativas de ambos a heap contam como raízes externas dos alvos. Estáticos imortais não referem heap. Não é necessário scanner conservador de ponteiros da pilha.

Coletar sincronicamente só em ponto consistente da thread Tatá: RC, máscaras, raízes, arestas, lista H e publicação correspondem, fila de zero drenada, nenhuma troca parcial de slot/contador. Preparação pendente pode existir se suas aquisições ativas estão protegidas/contabilizadas. Não coletar com ponteiro de trabalho sem âncora, commit parcial, durante soltura de arestas ou enquanto estrangeiro pode mutar grafo. Não executar usuário na coleta.

#### S08.5.2 Algoritmo de referência

1. Para cada v em H, saldo(v)=rc(v), limpar marca/estado de visita. Para cada aresta forte ATIVA u→v de H para H, descontar exatamente uma unidade de saldo(v), inclusive autorreferências e arestas repetidas. Saldo negativo é I0801.
2. Inserir todos os nós saldo>0 na fila de marcação: possuem referência externa de H. Marcar fecho transitivo de arestas fortes a nós H, cada alvo uma vez. Usar prefixo intrusivo; não alocar filas ou mover instâncias.
3. D=H sem marca. Classificar/separar TODOS os condenados antes de liberar qualquer nó. Enumerar suas ocorrências ativas. Arestas internas de D são eliminadas coletivamente, sem decrementos individuais. De D para fora de D liberar exatamente uma vez cada ocorrência, incluindo folhas/mensagens/texto. Um alvo H marcado continua com rota de raiz; não pode atingir zero por essa remoção. Folhas podem atingir zero e ser descartadas. Imortais permanecem. Não acessar aresta de nó depois de liberar sua memória.
4. Remover/desativar/liberar uma vez todos os D. Atualizar contadores, zerar suspeita/dívida/espera; verificar invariantes. Se RC/descritor/máscara/lista não correspondem, detectar I0801 e abortar em vez de percorrer estruturas de integridade desconhecida.

**Argumento de correção abstrata:** rc(v)=ext(v)+indegree_H(v). O desconto produz saldo=ext≥0. Marcação descobre exatamente H alcançável a partir das raízes externas. Se houvesse aresta de marcado a condenado, a visita o teria marcado. Logo nenhum D tem entrada de raiz externa/nó alcançável. Remover D em conjunto e descontar suas arestas externas libera a parte inalcançável sem invalidar valor alcançável. Folhas não têm caminho de volta; embargo e não escape garantem a exclusão segura de pendentes/stack roots. Esse raciocínio pressupõe todas as invariantes, não prova implementação nativa, LLVM ou alocador.

~~~tata
classe Nó:
    privado próximo: opcional[Nó] = ausente

    público função ligar(outro: Nó):
        este.próximo = outro

repetir 2 vezes:
    a = Nó()
    b = Nó()
    a.ligar(b)
    b.ligar(a)
~~~

Ciclos completos já permitidos em 06. Enquanto a/b/alias/snapshot permanece vivo, identidades não são coletadas. Perdidas todas as raízes, RC pode permanecer positivo, mas saldo zero e ausência de alcançabilidade permitem recuperar D. Não exigir rompimento manual de ciclo.

Custo da varredura: O(V+S+E), V=nós H, S=slots/tags/capacidade pertinente examinados pelo descritor, E=arestas enumeradas; espaço de trabalho adicional O(1) além de metadados intrusivos por nó. Fila de zero igualmente iterativa. Não prometer pausa constante/tempo real, nem que RC híbrida sempre supera outros coletores.

#### S08.5.3 Disparo e vida residual

Decremento com rc ainda positivo de nó heap rastreável publicado sinaliza suspeita; saturar dívida de eventos em 256. Toda perda de ciclo anteriormente alcançável envolve perda de aresta/raiz e pelo menos uma redução positiva no componente cíclico, inclusive durante cascata zero. Suspeita não é prova de ciclo; falsos positivos seguros.

- Drenar fila de zero, verificar em pontos consistentes após instruções relevantes de recursos, retornos/chamadas e backedges; instrumentar somente executável que pode criar H. Cobrir todos os laços/recursões relevantes no CFG final. Espera inicia 0 com suspeita e conta pontos seguros (satura em 4096). Dívida>=256 ou espera>=4096 dispara varredura no próximo ponto consistente. A contagem independe de novos allocations. Não prometer coleta enquanto processo permanece bloqueado sem ponto seguro.
- Antes de chamada confiável potencialmente bloqueante por tempo indefinido (IO), se suspeita, coletar em ponto consistente.
- Alocação heap válida recusada: se H e suspeita e ponto consistente disponível, coletar sem alocar e tentar UMA vez novamente. Caso contrário ou segunda recusa, F0801. Nunca loop infinito de tentativa. Preparações devem contabilizar máscaras/raízes antes de alocar.
- Na terminação normal, F recuperável sem handler ou F de recurso CONTROLADA, limpar raízes, drenar zeros, coletar H remanescente mesmo sem dívida e conferir ausência de nós de usuário sem raízes. Dados estáticos não são vazamento. Não prometer limpeza de estado corrompido ou processo abruptamente morto.

256/4096 são defaults do plano inicial, com alterações futuras somente versionadas e medidas; nenhum perfil pode desligar segurança/ciclos. Instrumentação de teste: contadores de nós/bytes ativos, ciclos, pausas/visitas, alocações/liberações e picos. Liberar um bloco pode não devolver imediatamente páginas do heap ao SO, por isso medir também memória privada, e não inferir leak de RSS isolado. Não expor free/manual RC/endereços ao autor.

### S08.6. Construção e publicação segura

Preservar DEC-103–107: resolver/adquirir argumentos externos antes de reservar objeto, criar identidade uma vez pendente com proprietário de construção e máscara, avaliar ancestral/defaults/corpo na ordem definida. Cada campo torna-se ativo só após sucesso de avaliação/adaptação. Nenhum handle ao pendente pode ser publicado/copiado para outro objeto, método/chamada/interface/referência de este antes da completude. Pendente mantém aquisições ativas como raiz externa de H. Publicar atomicamente somente depois de completude do construtor concreto (inserir em lista H se aplicável, transferir resultado). Em falha, limpar somente campos ATIVOS e temporários em ordem inversa de inicializações válidas, não drop genérico de campos ainda inativos; não retornar referência parcial nem desfazer efeitos independentes.

Com captura, análise must de campos recebe na entrada de handler a interseção do estado das rotas F recuperáveis que chegam ao protegido, não estado dos sucessos presumidos. Máscaras reais continuam por rota. Handler pode completar campos e publicar apenas se todos completos; finalmente recebe meet das saídas que de fato o alcançam, inclusive retorno/falha; X fatal pula código de usuário. Encadeamento ancestral exigido segue primeira instrução direta, não englobado por tentar no corpo derivado; falha de nova instância pode ser capturada pelo chamador.

~~~tata
classe Item:
    público n: inteiro
    público construtor():
        tentar:
            este.n = inteiro("abc")
        capturar erro:
            este.n = 0

item = Item()
mostrar(item.n)
~~~

Conversão produz F0303 se avaliada; captura atribui n, permitindo completude da rota recuperada. Handler que não definisse n poderia causar E0610. Isto é contrato e caso de fonte reconhecida pela gramática, não validação de frontend completo. 06 continua exigindo embargo de receptor pendente e CFG de completude real.

### S08.7. Classificação de falhas

| Categoria | Código | Contrato |
|---|---|---|
| Erro de compilação | E anteriores/E08 | Não gera executável aceito; não capturável |
| Falha recuperável de operação | F0301–F0308, F0401–F0407 e F0901–F0906 | Conservar estado válido; tratamento/propagação com cleanup |
| Lançamento textual de autor | F0804 | Recuperável |
| Preparação ambiental do hash | F0806 | Recusa do RNG local; recuperável, sem mutação parcial |
| Exaustão controlada | F0801 alocador recusou; F0802 orçamento de pilha; F0803 limite/contador representacional | Fatal controlada, não capturável; cleanup sem usuário |
| Defeito interno detectado | I0801 | Abortar por integridade; não tratar como falha recuperável |
| Encerramento abrupto externo | SO/hardware, AV, commit externo irrecuperável, processo morto | Não convertido em exceção segura; cleanup pode não ocorrer |

Uma F0305/F0407 é condição detectada antes de acesso/mutação inválida; estado continua íntegro, então pode ser recuperada. Uma AV real/use-after-free é defeito, não índice fora dos limites capturável. Separar operação de dados de bloqueio de recursos. Não tentar "recuperar OOM" com handler de usuário que poderia alocar/recursar. F fatal é comunicada com pacote e margem pré-orçados, limpeza sem alocar; nenhuma política dispensa. Avaliação constante/default inválida continua E com F causal, independente de try/otimização. Recursos e exaustão física dependem do plano/ambiente: MET-11 compara mesmos tipos/efeitos e falhas determinísticas em condições comparáveis, não exige igualdade de consumo ou mesma solicitação física recusada; ambas seguem o mesmo contrato de F de recursos e não podem esconder falha ou fabricar sucesso. Não antecipar falha de operação não executada, nem remover aquisição/efeito que a semântica declare observável.

### S08.8. Sintaxe e semântica de recuperação

#### S08.8.1 Extensão formal aditiva

TATA-GRAM-08 v0.8.0 ativa as quatro reservas de 02. Únicas alterações de produções anteriores e quatro novas produções:

~~~ebnf
instrucao_simples = ( variavel_explicita | declaracao_tipificada | instrucao_posfixa
                      | "parar" | "continuar" | "passar" | retorno | lancamento ), NOVA_LINHA ;
lancamento = "lançar", [ expressao ] ;
instrucao_composta = condicional | enquanto | para | repetir | escolha | detalhamento | protecao ;
protecao = "tentar", ":", bloco, ( captura, [ finalizacao ] | finalizacao ) ;
captura = "capturar", IDENTIFICADOR, ":", bloco ;
finalizacao = "finalmente", ":", bloco ;
~~~

Exigir ao menos uma cláusula: uma captura com binder obrigatório (sem tipo escrito) e finalmente opcional, ou somente finalmente. Cláusulas no nível da indentação de tentar, blocos comuns não vazios (passar para ação vazia). Sem capturas múltiplas tipadas/filtros, else especial, async, exceções como classes extensíveis nem destrutores de autor. 47 palavras ativas (43 anteriores + 4 reservas), zero reservas futuras antigas; de 81 para 85 produções nomeadas, expansão de 288 para 300 BNF, mesmos dois símbolos iniciais. O arquivo histórico v0.2.0 é intacto. Parser LR(1) validado, sem conflitos (15).

~~~tata
tentar:
    divisor = 0
    resultado = 100 / divisor
    mostrar(resultado)
capturar erro:
    mostrar("Falha:", erro.código, erro.mensagem)
finalmente:
    mostrar("Operação encerrada")
~~~

F0302 se divisão avaliada com zero, execução da captura, depois finalmente se não fatal; mostrar pode falhar por seu contrato. Exceções de linguagem não dependem de exceção de C++/SEH/VM.

#### S08.8.2 Tipo predefinido falha

Novo tipo nominal interno, selado, imutável e por valor, protegido no ambiente (DEC-73), não palavra reservada e sem construtor de usuário/cast arbitrário. Só valores de falhas recuperáveis válidas podem habitá-lo. capturar introduz vínculo imutável (não constante de compilação) desse tipo, novo no escopo da cláusula, podendo sombrear vínculo de escopo externo não protegido pelas regras anteriores; não vaza para irmãos/finalmente. Não redefinir nome protegido, redeclarar no mesmo escopo, reatribuir o binder ou modificar membros. tipos.inferência=explícita não requer anotação do binder (tipo determinado pelo comando, analógico a para); memória.armazenamento incide em seu slot local materializado.

| Membro somente leitura | Tipo | Significado |
|---|---|---|
| código | texto | Código completo, estável (ex.: TATA-F0302) |
| mensagem | texto | Descrição PT-BR de catálogo ou mensagem original do autor |
| arquivo | texto | Origem relativa/canônica de fonte; vazio se indisponível |
| linha | natural32 | 1-based ou 0 se indisponível |
| coluna | natural32 | posição segundo regras de 02 ou 0 se indisponível |
| suprimidas | natural64 | número saturado de falhas secundárias |
| primeira_secundária | opcional[texto] | Código da primeira secundária ou ausente |

Origem é operação causadora, não ponto do catch. Relançar preserva pacote. Membros são projeções lógicas, não offsets de record comum. Representação em 9.2, conteúdo mensagem gerenciado por valor. Pode copiar, passar, retornar ou armazenar em composto/opcional/lista/valor de mapa, sem fabricar códigos; rastrear handle de mensagem ativo. Igualdade por conteúdo dos sete membros, sem ordenação, não é chave de dicionário, não elegível como constante de compilação ou layout compacto. mostrar/escrever podem formatar como composto de campos fixos pelas regras 04, ou autor acessar .código/.mensagem. Sem reflection, stack trace ilimitado, captura de falha fatal ou herança de exceção. A etapa 10 integrará catálogo protegido, resolução dos membros, formato e comparabilidade aos exemplos anteriores; modelo 08 não implementa todo typechecker.

#### S08.8.3 lançar

- Com expressão texto, avaliá-la/adquiri-la uma vez e produzir F0804 com mensagem tal como valor UTF-8 (inclusive NUL) e origem da instrução. Não converter outro tipo implicitamente para mensagem.
- Com expressão falha, adquirir uma vez e propagar o MESMO pacote recuperável (mesmo código, origem, mensagem e metadados); pode preservar valor em função/retorno.
- Sem expressão, relançar pacote da captura lexical ativa mais interna. Permitido no escopo dela e seus sub-blocos (se houver outra captura interna, vale a interna). Não vale numa cláusula irmã finalmente, no protegido externo à captura, em função chamada dinamicamente por handler ou após escopo. Sem captura ativa E0802. 
- Falha na avaliação/aquisição do argumento precede lançamento, mantém seu código original, não encapsular como F0804. Aquisição de mensagem pode falhar por recurso como outras aquisições. lançar não produz valor; é canal terminal F (ou X se preparação fatal). Tipo incompatível (por ex. inteiro, opcional[falha]) E0802.
- Não aceitar lançar em valor/expressão constante nem falsear F ao alcançar código não tipado.

~~~tata
tentar:
    tentar:
        lançar "Valor inválido"
    capturar interno:
        lançar
capturar externo:
    mostrar(externo.mensagem)
~~~

#### S08.8.4 Canais e sequência de cláusulas

N normal, R retornar (valor adquirido se necessário), P parar, C continuar (destinos lexicais anteriores), F falha recuperável, X recurso fatal controlado. Todos têm cleanup obrigatório de slots/mascaras do bloco encerrado, antes de entrar na próxima cláusula; não repetir execução de bloco.

1. Executar protegido uma vez. Se saída F e captura presente, limpar protegido, transferir pacote a binder de handler e executar handler uma vez. O canal do handler substitui F original (relançamento pode conservá-la). Falha na captura não é capturada pela mesma cláusula. N/R/P/C ignoram captura. X ignora handlers/finalmente de usuário.
2. Para qualquer canal N/R/P/C/F após passo 1, se finalmente existe, executá-lo uma vez após cleanup dos escopos encerrados, com saída pendente enraizada internamente. finally tem escopo próprio, não lê binder/local encerrado de irmão. Se concluir N, manter canal, resultado e pacote pendentes. Se tiver R/P/C que sairiam de finally, E0804 estático; destinos de laço/escolher dentro do finally são permitidos.
3. Se finalmente produz F nova: 
   - canal N/R/P/C pendente: descartar resultado temporário/continuação quando aplicável, adotar F nova;
   - canal F primária pendente: manter primária; guardar código da primeira secundária se ainda não registrado e somar suprimidas = sat_u64(antigas + 1 + secundárias_da_nova), descartar packet secundário após extrair código. Registrar causa sem lista ilimitada/alocação/risco de ocultar primeira falha. Não prometer guardar todas mensagens/stack traces secundários; expor contador e primeira (8.2). Não imprimir stderr espontâneo em falha depois recuperada.
4. Se finalmente produz X, descartar pendente com cleanup interno, X prevalece e propaga; nenhuma cláusula futura de usuário executa em rota X. Fatal pode informar contexto anterior em diagnóstico pré-orçado, sem promessa de manter mensagens completas. Se entrou na proteção com X pendente, não executar finally de usuário.
5. Término N de handler é recuperação explícita; não transformar falha em valor por perfil. Sempre executar cleanup interno obrigatório mesmo quando nenhuma finalização de usuário roda, salvo corrupção/encerramento externo (7).

~~~tata
função exemplo() -> inteiro:
    n = 10
    tentar:
        retornar n
    finalmente:
        n = 20

mostrar(exemplo())
~~~

Resultado lógico 10: R já adquiriu valor antes de finally, não reavaliá-lo. Se referência de classe, mesma identidade retida (mudanças válidas de seus campos podem ser observadas); se valor de lista, snapshot independente. Se finally falhar, descartar R conforme regras.

~~~tata
tentar:
    tentar:
        lançar "Falha primária"
    finalmente:
        lançar "Falha secundária"
capturar erro:
    mostrar(erro.mensagem, erro.suprimidas, erro.primeira_secundária)
~~~

Primária F0804 e uma secundária F0804 registrada. Contrato previsto, não execução de fonte. Se finalmente produzir recurso fatal, não chegar ao handler.

#### S08.8.5 Fluxo estático e inicialização

Estender DEC-76/77: cada operação tem saídas possíveis F/X conforme efeitos/provas além de N; lançar tem canal terminal e não é R fictício. Para proteção, se F possível e captura presente, substituir F pelas saídas do handler; X não chega a finally. Compor demais canais com finalmente: N preserva saída pendente, F resulta F, X resulta X. Controle R/P/C que escaparia de finally é E0804 (validar alvo lexical, não rejeitar laços inteiros internos). Analisar todo código quanto às regras estáticas, mesmo inalcançável. Função não vazia sem rota N até fim (apenas R/F/X válidos, ou destinos consumidos por controle) tem cobertura apropriada. Se handler transforma F em N e o fim fica sem resultado, E0503. Campos de construtor seguem 6 (meet de rotas reais capturáveis). Limitação do oráculo de 08: composição de saídas fornecidas e descritores, não CFG inferido do fonte.

~~~tata
função ler_seguro(n: inteiro) -> inteiro:
    tentar:
        retornar 10 / n
    capturar erro:
        retornar 0
mostrar(ler_seguro(0))
~~~

#### S08.8.6 Integração de erros.tratamento (DEC-142–143)

Manter domínio mínimo F03/F04 e acrescentar F0804/F0806 recuperáveis; APIs da Etapa 09 terão resumos de falhas definidos. Recursos F0801–03 são canal fatal obrigatório, não capturável: explícito reconhece a política global terminal desses códigos, registrando separadamente em inspeção e NÃO afirmando impossíveis/sem falha. I0801 e encerramento externo não são operações normais permitidas a ignorar.

Sob erros.tratamento=explícito, cada operação recuperável residual (inclusive resumo indeterminado de efeitos recuperáveis de chamada) requer prova de impossibilidade ou reconhecimento explícito por:
- contrato de tentativas que representam condição específica por opcional (tentar_converter, obter, ler_opcional), sem capturar falha de argumento/transporte;
- capturar lexical cobrindo o protegido, inclusive efeitos conservadores de chamadas alcançadas (todos recuperáveis); não cobre seu próprio handler ou finalmente, e finalmente sozinho não reconhece;
- lançar da própria falha/relançamento, distinguindo falhas de avaliação do argumento;
- sub-região propagar/automático conforme 07, ou tratamento de API validado.
Resumos conservadores por SCC/ponto fixo de rotinas, genéricos, overrides e intrínsecos; indeterminado não é sem falhas. Reconhecimento do caller não dispensa disciplina lexical do callee; o caller ainda reconhece efeitos que saem de callee após recuperação. Sem prova/cobertura/reconhecimento, E0708. Política não cria handler, não altera pacote. Corresponder ao novo estado de captura no frontend de 07 é extensão prevista, não nova chave.

~~~tata
detalhar(erros.tratamento = explícito):
    tentar:
        linha = ler()
        mostrar(linha)
    capturar erro:
        detalhar(erros.tratamento = propagar):
            mostrar(erro.código)
~~~

I/O do handler pode falhar F0404, aceita pela sub-região propagar, não pela captura irmã. Tirar esse reconhecimento sem cobertura externa resultaria E0708. Não converter EOF/transport/encoding conjuntamente em ausência. Falha de constante/tipo nunca reconhecível por runtime.

### S08.9. Convenção de chamadas, falhas e lowering

#### S08.9.1 Status e transferências explícitas

Na Tatá IR única, arestas de status e limpezas explícitas. Não depender de C++ throw, Rust panic/unwind, SEH ou stack walk para semântica de F; helpers da confiança devem retornar status e não propagar panics entre fronteiras. Uma F é resultado de condição verificada, não defeito que pode ser capturado. 

**ABI canônica interna v1:** para rotinas que podem propagar falha, desconhecidas, interfaces/virtuais e fronteiras entre módulos/artefatos, retorno nativo natural32 de status (0 sucesso, demais código de F, decimal 301 para F0301 e assim por diante). Caller fornece slot canônico alinhado para resultado (se não vazio) e para pacote de falha; ambos inicialmente inativos. Ordem lógica de argumentos: ponteiro interno saída_resultado se houver, saída_falha, receptor se houver, parâmetros em ordem. Abaixar via convenção x64 (incluindo agregados indiretos e áreas de home/shadow), não reinventar ABI do SO. Sucesso ativa somente resultado (ou nenhum se vazio), pacote fica inativo; falha ativa somente pacote, resultado inativo. Status deve corresponder à tabela de códigos/canal. Não ler/destruir ambos ou confundir 0/ausente. Slots de saída possuem tamanho/vida/alinhamento validados; são buffers canônicos, não redefinidos pelo detalhamento do caller.

Resolver/segurar receptor, avaliar/adquirir argumentos em ordem, snapshots/scope previstos, adaptar para ABI antes de ingresso. Temporários de argumentos são proprietários de caller até entrada; checar custo de frame antes de entrar. Em ingresso, callee recebe aquisição de parâmetro por valor (pode ser movimento provado, caller marca slot já consumido); se não entrou, caller dropa o que estava ativo. Receptor pode ser emprestado internamente, ancorado por pin do chamador até saída; armazenar referência publicada a este requer aquisição forte, não empréstimo exposto. Callee limpa parâmetros/locais/pendentes em todos canais e transfere resultado ou pacote a caller; liberar carga de frame após cleanup. Verificar máscaras e arestas/outputs após otimizações. Conservar ordem final das avaliações.

**Fast path privado:** somente com prova completa (depois da checagem de ingresso e de preparar args) de ausência de F/X de rotina/alvos, convenção interna privada pode usar retorno direto conforme ABI ou slot de resultado sem pacote. Não mudar assinatura pública/slot/cliente, fornecer wrapper canônico onde necessário. Seleção especulativa por preferência não basta. Especializações/inlining podem elidir overhead por prova e respeitando todas políticas de origem, mantidas operações lógicas. Sem prova manter ABI canônica. Não confundir ausência de unwind nativo com ausência de F. Sem promessa de custo zero quando há falha potencial.

#### S08.9.2 Pacote fixo

32 bytes, alinhamento 8:
- offset 0: natural32 código (0 reservado inativo/sucesso); offset 4: natural32 índice de origem (0 desconhecida), tabela estática mapeia arquivo e posição; compilar erro E0801 se limite não representável.
- offset 8: handle texto da mensagem (catálogo imortal para F normal, aquisição de texto para lançamento).
- offset 16: natural64 suprimidas.
- offset 24: natural32 primeira_secundária (0 se nenhuma), offset 28: reserva 0. Contagem satura de forma segura; primeira código conhecido. 
- O tipo falha usa pacote de F recuperável ativo; acessos aos campos lógicos recuperam textos imortais de tabelas, mensagem adquirida, códigos/posições. Igualdade por conteúdo, não memcmp. Registro de scanner/drop enumera apenas handle de mensagem ativa. Recursos fatais também usam pacote, mas nunca são materializados como valor capturável. Na falha controlada, não alocar objeto de exceção/stack trace ou buffer novo para registrar OOM/pilha/limite.

A saída fatal usa margem, mensagens e buffers pré-orçados e propagação explícita, limpeza sem código de autor. Na raiz, limpar/encerrar grafo consistente, diagnóstico PT-BR best-effort stderr (não stdout), escapar controles/NUL da mensagem por comprimento; não usar mensagem dinâmica como formato printf. Se emissão do diagnóstico falhar, conservar falha primária e código de saída; não laço de diagnóstico novo. Se I0801, diagnóstico mínimo e abort sem confiar na integridade do grafo; sem promessa de cleanup nesse caso. 

| Código de saída do exe | Contrato |
|---:|---|
| 0 | Término normal, inclusive F recuperada |
| 1 | F recuperável não tratada até raiz |
| 2 | F de recurso fatal controlada |
| 3 | I de invariante detectada |
Código externo abrupto do SO pode diferir; CLI do compilador/inspector é Etapa 09, código distinto. Sem API de encerramento arbitrário para burlar finally.

#### S08.9.3 Proibir UB/poison no backend

| Operação | Contrato de lowering e verificação |
|---|---|
| Aritmética | Intrínsecos de overflow ou prova de faixa; F0301, nsw/nuw somente por prova |
| Divisão/resto | Verificar divisor zero e resultado min/−1 quando aplicável antes de instrução inválida; preservar F0301/F0302 |
| Shift/potência/cast | Validar domínio/representabilidade; não depender de shift/cast truncado indevido |
| GEP/alignment/nonnull/noalias | Somente dentro de alocação viva e largura/alinhamento reais; flags com certificado válido |
| Opcional/objeto pendente | Máscara/tag ativa domina load/uso/liberação; sem ler bytes indeterminados |
| Reserva/borrow | Identidade, vida e efeitos conservadores; reverificar após passe |
| Decimal | RNE, finito, zero sinalizado DEC-34; sem fast-math/FMA/reassociação que altere bits/ordem/falhas |
| manter/nenhuma | Checagem/limite de transformação preservado até artefato final |

A referência LLVM (16) documenta que flags/operações podem resultar em poison e UB; emitir condições com F Tatá ANTES de tal situação. Se manter exige uma guarda que backend eliminaria, representar mecanismo conservável e verificável de verificação/barreira/runtime, auditar artefato; sem capacidade, recusar exigência estrita E0709. Não só validar IR antes das otimizações. Portas auditadas com SO; não expor endereço bruto de memória, chamadas nativas inseguras, callback de vida desconhecida ou panic entre convenções. 

A projeção semântica 07 continua única, com eventos lógicos de adquirir/soltar e falha/limpeza explícitos. Plano e inspeção acrescentam máscaras, pins, empréstimos, contagem/coleção atribuída, custos de frame, layout, status e canal/resumo de falhas/provas por origem. Sem execução do programa pelo inspetor; distinguir operação prevista e transformação comprovada de medida real. Se não puder verificar nenhuma/manter/incorporação na representação final, não dizer aplicada.

### S08.10. Concorrência e paralelismo — futura

Versão 1.0 sequencial na thread Tatá (DEC-13), RC não atômico, coleta síncrona, reservas lógicas sem locks de usuário. Serviços confiáveis do SO só atuam nos limites auditados e não acessam grafo Tatá de outra thread nem chamam usuário concorrentemente. Sem threads/async/memória compartilhada/automática paralelização nesta versão. Não tornar um contador atômico e alegar que toda a linguagem é thread-safe.

Prioridade futura:
1. Domínios isolados e passagem de mensagens (imutável/cópia ou transferência comprovada de propriedade de grafo sem aliases externos). RC local e coleta por domínio; barreiras de publicação/transferência incluindo ciclos, sem mover stack/borrow/reserva ativa de domínio.
2. Congelamento/compartilhamento imutável com regra de duração e tipo capaz de atravessar thread; sistema de tipos e restrições a definir, não palavras inglesas novas.
3. Tarefas estruturadas, cancelamento por canais com cleanup e agregação de falhas com ordem definida; paralelismo por partição independente e prova de ausência de corrida/reserva invalidada; não reordenar efeitos ou aritmética real.
4. Somente após especificação/prova/testes: compartilhamento mutável sincronizado, atomics com ordens de memória, lock/atores, coletor com barreiras/coleta de ciclos concorrentes apropriados, testes de races/deadlocks/vida cross-thread e desempenho. Algoritmo síncrono de 08 NÃO é seguro frente à mutação concorrente sem redesign justificado.

Nenhuma dependência nova ou sintaxe reservada para esses objetivos futuros agora; testes futuros e custo avaliados antes de ativar.

### S08.11. Minimizar custo e dependências

O runtime inicial inclui módulos de ligação seletiva: inicialização/saída/diagnóstico fatal, operações de tipos usadas, armazenamento/detach/RC quando necessário, tabelas de tipo/dispatch se OO, coleta de ciclos somente se grafos rastreáveis possíveis, I/O essencial e funções relevantes. Integrar via Tatá IR e análise de código efetivamente usado; biblioteca estática/sections e eliminação segura de código não referenciado, não carregar VM, runtime .NET, interpretador Python ou distribuição LLVM no aplicativo. Biblioteca do compilador não equivale a dependência do .exe. A distribuição offline/SDK/import libs e licenças continuam implementação/Etapa 09. Usar heap/console/clock/arquivos/RNG do SO via adaptadores auditados, sem rede/telemetria obrigatória. C/C++/Python no kit 08 são validação e comparações, **não** novas dependências da Tatá.

Prioridades de custo a verificar:
- escalares e agregados diretos, nenhuma gestão de referências para campos sem recurso;
- estruturas contíguas/tipadas, metadados por backing, não boxing de cada inteiro;
- texto estático e vazio imortal; contador não atômico em versão sequencial;
- mov/retenções omitidas por prova de vida, COW sem afetar semântica, drops gerados por tipo; não varrer todos valores escalares para RC;
- prova de escape e dimensionamento de pilha quando vantajoso, controle por detalhar, sem fallback escondido;
- redução de chamadas de status por incorporação/ABI privada infalível provada, desvirtualização apenas de alvo único;
- scheduler de coleta somente quando necessário e com dívida; medir pausas/custos de scans, evitar loop de GC em todo código aritmético;
- preservação de guardas/provas/alinhamento/falha/ordem na geração final; nenhum modo rápido inseguro. 

Sob perfis equivalentes, executar teste diferencial de saída e efeitos. Não inferir vitória de COW/RC/compactação: detaches, metadata, coleta, checked math, pilha, crescimento e custo de conversões podem aumentar consumo/latência; métricas e riscos explicitados. Se meta não atingida investigar perfis e implementação, não reduzir segurança ou mudar workload para caber.

### S08.12. Protocolo de desempenho (MET-01–11 preservadas)

#### S08.12.1 Cargas congeladas

O kit inclui benchmarks/plano_benchmarks.json com parâmetros, geradores determinísticos, algoritmo, saídas lógicas esperadas (soma/assinatura matemática de saída), bytes de carga lógica, escopo de métrica e estado de referências. Inclui fontes Tatá B01–B10 reconhecidas sintaticamente; NÃO executadas. As três primeiras cargas possuem núcleo de referência C e C++ que compartilha o algoritmo implementado, com wrappers de arrays C e vetores C++, verificação de limites e aritmética. Verificou-se CORREÇÃO desses seis resultados em Linux GCC, não tempo por linguagem. B04–08 ainda precisam implementações comparativas C/C++ completas, independentes/otimizáveis sob contrato e integração com Tatá nativa; não calcular MET-01 por subset. O protótipo de coletor separado não é a referência de tempo de B06.

| ID | Carga (parâmetros fixos) | Alvo | MEM (payload lógico) |
|---|---|---|---:|
| B01 | Reduzir 4.194.304 inteiro32, 8 passagens | loops/aritmética/lista | 16 MiB |
| B02 | Multiplicar matrizes 192×192 inteiro32 com acumulador inteiro64 (linha-major i,j,k) | kernel e bounds | 288 KiB de entradas |
| B03 | Mergesort bottom-up estável, 4.194.304 inteiro32 com duplicatas | comparação, duas sequências e movimentação segura | 16 MiB de entrada (scratch adicional) |
| B04 | Cópia lógica de 4.194.304 inteiro32, alterar cópia e reduzir original/cópia | COW/snapshots e retenção | 16 MiB |
| B05 | Texto criado por 21 duplicações do padrão A, é, U+1F642, U+0000 | UTF-8/escalares, concatenação | 16 MiB |
| B06 | 64 lotes de 4.096 pares de objetos cíclicos, manter raízes de lote e liberar na saída | alocação, identidade, ciclos, cleanup | contagem de pares; não MET-02 |
| B07 | 131.072 referências de interface alternadas entre dois concretos, 32 passagens | despacho, identidade | não MET-02 |
| B08 | 1.048.576 pares de natural64/inteiro64 em mapa, atualização/remoção/reinserção | hash, ordem e valores | 16 MiB de pares |
| B09 | mostrar("Olá, Tatá!") mínimo | partida, memória e tamanho exe+componentes | fora MET-01/02 |
| B10 | fonte 1.000 linhas lógicas (52 funções geradas, genérico, registro, classe, lista, detalhes e captura, chamadas a todos) | compilação completa e memória agregada | fora MET-01/02 |

MET-01 usa B01–08 todos; MET-02 B01/03/04/05/08 por carga >=16 MiB. Considerar construção de entrada em memória, operação e cleanup final mais saída curta verificada em tempo de parede do processo (I/O de ficheiro/rede não integra essas tarefas). Medir também núcleo sem construção em série complementar, com instrumentação comum e não comparável diretamente à métrica principal. B09 separado para tempo de partida/término, B10 para compilação; não incluir compilação no tempo B01–08. C e C++ podem usar estratégias de armazenamento legais eficientes (por ex. reservar capacidade conhecida quando prova permite), sem mudar algoritmo lógico, número de passagens, ordem de efeitos, verificações/falhas/identidade/snapshot e entrada. Se uma estratégia física altera a pressão, medir e documentar; não penalizar artificialmente referências nativas com cópias desnecessárias, nem omitir recuperação exigida em ciclos. Compilador pode otimizar somente por prova; impedir substituir workload por resposta constante pré-calculada, demonstrar que trabalho/saída corretos existem na IR/máquina e executar variantes de entrada para conformidade. Comparação "C normal, sem checks" somente informativa separada e não conta para portões.

Os geradores independentes definem saídas via matemática/fecho/consulta do manifesto (por ex. histograma da permutação de 16 bits em B03, fatoração da soma matriz B02). Hash de sequência de saída usado em B02/B03/B08 é assinatura aritmética de teste, não hash criptográfico: h=(257*h+v+2^31) mod 1.000.000.007, h0=0, v em inteiro de domínio de saída escolhido; cálculo natural64/int64 representável e verificado. Não descartar verificação exata de resultados em execução de conformidade/variante independente só porque checksum bate. No kernel C/C++ de B03 há verificação adicional de cada elemento por histograma; remover/separar essa verificação extra igualmente no comparativo futuro se ela não integra as outras referências. Não usar checksum/histograma para gerar saída em lugar de executar mergesort. B06 instrumentado deverá exigir ausência de nós vivos após término controlado, não deduzir isso do checksum; B04 variante de conformidade muta fonte durante para, B08 verifica ordem e igualdade.

#### S08.12.2 Ambiente, ferramentas e procedimento

Conservar máquina proposta em 01: Windows 11 x64, i5-12400, 16 GiB RAM, SSD NVMe. Outra máquina apenas se registrada, comparar as três implementações na MESMA máquina/configuração. Esta não é descrição do ambiente do usuário; validações aqui foram Linux x86_64, não Win64. Fixar LLVM/Clang/LLD, compilador Tatá, flags, arquitetura x86-64 comum, toolchain/SDK/runtime, versão/build SO, firmware, CPU/threads, RAM, armazenamento, energia/temperatura/interferências, segurança, host de teste, hashes de fonte/insumo/binário, configurações de coleta e hash, política de detalhamento. Mesma família Clang para referências C e C++ (lançamento ponto inicial -O2 sem fast-math, alvo ISA comum, mesma política não paralela), build Tatá lançamento equivalente; não comparar -O0 a -O2. C/C++ GCC usados aqui só para smoke de corretude; performance no alvo proposto não medida.

- Fixar agenda alternada/randomizada pré-gerada por seed, aquecimentos ≥5 e amostras medidas ≥30 por linguagem/tarefa/configuração. Executar processos separados, sem reutilizar processo aquecido (SO pode ter cache de arquivo; nível de warmup documentado). Aquece hardware/cache de forma simétrica; não selecionar runs favoráveis. Ambiente quieto, I/O captura idêntica fora da medição de kernels; registrar perda/falha/interrupção de execução e não publicar razão de amostra incompleta. Repetir série completa justificada se instável.
- Cronometrar wall-clock com relógio monotônico de alta resolução do host, ex. QueryPerformanceCounter/Wrappers validados; tempo de CPU opcional separado. Capturar stdout/exit e confrontar contrato integral, erros. Reportar mediana, P95 pelo posto ceil(0,95 n), distribuição/brutos e variação (IQR/percentis). Não usar média aritmética de tempos apenas.
- Memória: medir pico de commit privado por processo Windows (PROCESS_MEMORY_COUNTERS_EX.PeakPagefileUsage conforme documentação, não WorkingSet/RSS); para MET-02 mediana dos picos, para B09 absoluto pior pico dos runs medidos. Método e unidades no log. Não confundir reserva virtual de pilha com memória privada comprometida. Para B10 usar job que contenha toda árvore de compilação/backend/vínculo e contador de pico agregado compatível, registrar também amostragem simultânea e método de confirmação (p. ex. job PeakJobMemoryUsed e auditoria de membros/sem escape; amostragem a cada ≤5 ms se necessário, que pode subestimar picos curtos). Validar método de commit/agregação no alvo antes de aceitar; amostra de pico só inferior não comprova limite. Encerrar sem misturar heap do harness com árvore medida, incluir todos processos filhos e evitar soma de picos independentes de processos não simultâneos.
- B09: saída redirecionada UTF-8 prevista em 04, status 0, tempo criação+término em processo separado, perfil lançamento. Contar bytes reais de .exe e privados indispensáveis (DLL do SO excluída conforme 01, símbolos externos separados; não esconder runtime em componente omitido).
- B10: gerar fonte precisamente 1.000 linhas lógicas antes da janela, sem cache de artefatos de compilação/incremental, toolchain local já instalado; cronometrar driver/análise/backend/link completando executável. Validar saída executando binário fora da janela de compilação, registrar checksum/exit e memória de árvore. O gerador incluído produz 1000 linhas lógicas/52 funções, saída esperada 3129; organização em módulo futuro pode ser carga adicional, não alterar principal sem versão.
- MET08: inventariar todo kit offline essencial instalado, incluindo documentação/runtime/bibliotecas/ferramentas exigidas e componentes privados, excluir pacotes opcionais só conforme definição. Registrar instalação sem rede, licenças/pesos. 
- Testar configurações de detalhe automático vs explicitamente equivalente, manter e eliminar_com_prova, velocidades/tamanho, pilha/dinâmica/compacta e incorporação. Medir custo/benefício separado, verificar sucesso/falha definida e projeções de IR antes de aceitar razão. Não usar otimização que mude cálculo, alivie guarda ou suprima falha. Comparar todas tarefas e reportar restrições incapazes de atender prova.

#### S08.12.3 Metas sem alteração

| ID | Critério de 01 preservado |
|---|---|
| MET-01 | Média geométrica das razões Tatá/ref mediana por tarefa <=1,30; nenhuma >1,75 |
| MET-02 | Média geométrica das razões de picos privados medianos <=1,50; nenhuma >2,00 |
| MET-03 | exe mínimo + componentes indispensáveis <=2 MiB (lançamento) |
| MET-04 | pico privado programa mínimo <=16 MiB |
| MET-05 | P95 partida+término B09 <=100 ms |
| MET-06 | P95 compilação completa B10 <=3 s |
| MET-07 | pico agregado privado da árvore B10 <=512 MiB |
| MET-08 | kit offline essencial <=250 MiB |
| MET-09 | 100% da conformidade obrigatória e nenhuma falha de memória conhecida dos recursos suportados |
| MET-10 | todas instalações/compilações/inspeções/execuções obrigatórias offline |
| MET-11 | 100% pares equivalentes com projeção semântica e resultados/falhas definidos iguais |

Para cada tarefa e métrica, referência = menor mediana entre C e C++ equivalentes válidas, pode ser linguagem diferente para tempo vs memória. Calcular média geométrica exp(sum(log(razões))/n), não média de tempos ou soma de MiB. Se referência ausente, inválida, resultados diferentes ou casos omitidos, MET-01/02 indeterminadas, nunca completar com números sintéticos. O analisador incluído valida manifesto/hash, configuração de métrica, registros completos, saída/status, quantidade/ordem/hashes mínimos, calcula medianas/P95/razões/limites de MET-01–08. Exige registros fornecidos e declarados medição Windows x64 para cálculo marcado real, NÃO autentica hardware, evidência de prova, logs nem executa coleta; revisão do raw data e agenda necessária. Tem modo de teste explicitamente sintético, incapaz de declarar aprovação de release. MET-09/10/11 requerem suites reais, não marcadores bool autoatribuídos. Critério de 01: meta falha exige investigação registrada e correção ou revisão explícita, nunca retirar casos ou relaxar segurança para passar.

Nenhum benchmark da Tatá foi executado; runtime/compilador ainda não existem. Nem uma das metas MET-01–11 está declarada atingida nesta etapa. O kit C/C++ de 3 tarefas foi executado exclusivamente para confrontar saídas, sem guardar tempos/picos; a aritmética do analisador foi testada com dados artificiais rotulados.

### S08.13. Critérios de segurança e testes de implementação

Antes de release, converter situações do kit/modelos e exemplos em testes de frontend/IR/execução Windows, ampliar contraprovas e verificar tanto sucesso como diagnóstico/falha:
- rastrear CFG/recurso/borrow de fonte, inicialização e máscara em todos ramos, joins, loops, retorno antecipado, handler/finalmente e construção; não ler ou drop inativo. Checar estado de slots da ABI imposto por status e vida de receiver/params/return/pacote.
- testar contagem em aliases, duplicatas de aresta, autociclo, ciclo com raiz/pin/snapshot, pendente e nested containers/records/options, ciclos desconectados, remover raiz, retenção de folha, cleanup massivo e repetir churn sob orçamento. Comparar GC com alcance independente em grafo instrumentado. Não executar callbacks durante descarte e garantir ausência de double-free/use-after-free/leaks em testes obrigatórios.
- verificar alocação/offset/stride/max-size/alinhamento em cada operação, falha injetada em TODOS sites potencialmente falíveis, inclusive staging COW, construção e nested mutation: nem destino parcialmente publicado nem contador/slot perdido. Testar recursos `HeapAlloc` recusados/retry, refs limite com fixture, stack deep e guardas antes de prolog; verificar metadados e probe com executável PE real. Medir stack helper/margem antes de admitir suporte. Não tentar capturar falhas do SO como seguro.
- teste de pilha explícita/fallback automático que não escapa, rejeitar estrita de objeto escapado, valor de heap em slot de pilha; máscaras nos retornos. testar descompactação/ABI, alinhamento e acesso a tags/slots inativos, subtipagem/visão, layout de base e derivada. Fuzzing de fonte/tipos/IR e scanner de UTF-8, mapa colisões e adversariais, conversões, tamanho e inicialização.
- testar `detalhar` com restrições e guardas reais após LLVM/LLD, efeito de aliases/retenção, guardas mantidas/elisão com prova, "incorporação exigida" não atendida e perfil nenhuma. Compilar debug e release, comparar IR, resultado e falhas, incluindo I/O e finally; não tirar guardas por velocidade.
- testar falhas definidas F numéricas e de IO/coleções, rejeição E, propagação/captura/finalização/lançamento/suprimidas, fatal skip de usuário mas cleanup interno, diagnóstico best-effort, ausência de execução de código inválido/efeitos repetidos, stdout parcial permitido. Captura externa, abertura de argumentos, F do handler, R pendente substituído por F, loops e máscaras na construção.
- Planejar verificadores de IR e ferramentas de sanitização em build de teste: ASan/UBSan e inspeção de alocações/liberações/leaks com ferramentas suportadas no alvo, debug guards/assertivas de RC e canários/máscaras no runtime de teste, fuzz de estados e processos, análise estática e audit de fronteiras unsafe Rust/Win32. Sanitizers são complemento, não prova formal; não suprimir erro ou considerar ASan em Linux como conformidade de Windows. Leak-check nativo em Windows e CI repetível são critérios pendentes. Sem acesso a máquina Windows nesta etapa. 
- Dados do autor e ambientes de compilação não são confiáveis; usar validação de UTF-8/Unicode16, limites de recursos do compilador, parser/LLVM versão fixada, sandbox de build quando apropriado no plano do compilador. Dependências com hashes/licença/oficial, sem download implícito. Não oferecer código de fonte que possa abusar de ponteiros brutos.

### S08.14. Diagnósticos adicionados

| Código TATA- | Causa | Mensagem/conduta pretendida |
|---|---|---|
| E0801 | Layout/frame/ABI/limite interno estático não certificável, tipo/estrutura de suporte impossível | Indicar condição, trecho e restrição; revisar planejamento (E0706/07/09 quando exigência de política é a causa) |
| E0802 | Forma/tipo de lançar inválido ou relançamento nu fora de captura | Use texto/falha ou relançamento dentro de captura |
| E0803 | Construir tipo selado falha, reatribuir binder ou escrever membro somente leitura | Variável de captura é imutável; cópia de valor em novo vínculo é permitida |
| E0804 | retornar/parar/continuar saindo de finalmente | Mover controle para depois da proteção ou usar destino interno válido |
| F0801 | Recurso de heap recusado após estratégia de retry definida | Fatal controlada, cleanup pré-orçado; informar alocação/limites sem alocar erro |
| F0802 | Orçamento de frame/pilha excedido antes de ingresso | Fatal controlada; diagnosticar profundidade/limite, nunca continuar em frame inválido |
| F0803 | Limite representacional de recurso, capacidade/offset/contador | Fatal controlada; não truncar/contornar |
| F0804 | lançar texto | Falha recuperável, mensagem/origem preservadas |
| F0806 | Falha obtendo seed do hash do SO | Falha recuperável antes de commit |
| I0801 | Violação detectada de invariante interna (não falha de usuário) | Abortar de forma segura e registrar bug; não tratar como F recuperável |

O número F0805 é deixado sem definição, não alias/valor selecionável. Códigos E/F anteriores permanecem, incluindo F0301–08/F0401–07; E0708 disciplina, E0503 cobertura, E0610 inicialização, E0305 escopo. Código de falha fatal não pode habitar tipo falha, e I não é ação do usuário. Diagnósticos devem indicar posição/área, origem de política, condição e sugestão EDUCATIVA sem recomendar ignorar guardas. Detalhes finais em Etapa 10.


---

## S09 — Biblioteca padrão e ecossistema

**Origem:** Tata_Etapa_09_Biblioteca_Ecossistema_v0.9.0.md. C01–C14 e capítulos específicos prevalecem apenas nas sobreposições expressas.

### S09.1. Base, escopo e invariantes

A Tatá mantém o propósito da Etapa 01: programas simples sem classe ou função de entrada declarada, tipagem estática/inferência, fonte em português brasileiro, objetos opcionais, segurança de memória por padrão e objetivo (não promessa) de desempenho próximo de C/C++. O compilador planejado usa Rust e uma IR semântica única, abaixada para LLVM e vinculada com LLD. O executável deve ser nativo e offline. A biblioteca não será um interpretador, máquina virtual, serviço em nuvem ou instalador de dependências durante a execução.

A Etapa 09 não introduz palavras reservadas, sintaxe de importação, tipos fundamentais, regras de propriedade ou uma segunda IR. A gramática normativa permanece **Tata_Gramatica_v0.8.0.ebnf**: 47 palavras-chave, 85 produções nomeadas; expansão em 300 produções BNF, estados LR(1) 2.093 para entrada e 2.009 para módulo, sem conflitos nos modelos anteriores. Preservam-se regras de Unicode 16.0, NFC dos identificadores, caixa e acentos exatos, UTF-8, blocos por indentação, função e módulo, visibilidade, inferência, sobrecarga, genéricos, OO, registro, captura e as 11 políticas de detalhamento. Não se reinterpretam números, textos, valores ausentes ou precedência.

A documentação desta etapa complementa; não substitui versões aprovadas. Até a Etapa 10 consolidar os documentos, os contratos anteriores continuam normativos. Se houver incompatibilidade que requeira alterar um desses contratos, registrar o conflito e pedir decisão: não modificar silenciosamente. O registro de integridade produzido pelo kit compara os documentos e arquivos publicados anteriormente.

#### S09.1.1 Escopo de entrega por prioridade

| Componente | Alvo | Estado em 0.9.0 |
|---|---|---|
| Operações já predefinidas, console e conversões | 1.0 obrigatória | Especificações 03–08; não reimplementar como outro subsistema |
| biblioteca.matemática | 1.0 obrigatória | Catálogo e modelo parcial |
| biblioteca.textos | 1.0 obrigatória | Catálogo e modelo parcial |
| biblioteca.coleções | 1.0 obrigatória | Catálogo e modelo parcial |
| biblioteca.caminhos | 1.0 obrigatória | Catálogo e modelo lexical |
| biblioteca.arquivos | 1.0 obrigatória | Catálogo e sistema de arquivos virtual de referência |
| biblioteca.pastas | 1.0 obrigatória | Catálogo e sistema de arquivos virtual de referência |
| biblioteca.tempo | 1.0 obrigatória | Catálogo, calendário e conversões de referência |
| Gerenciador de pacotes locais e travas | 1.0 obrigatória | Formato e modelo em memória |
| CLI, formatador, inspeção | 1.0 obrigatória | Contratos; parser, formatação mínima e enquadramento de referência |
| Integração VS Code | 1.0 opcional para o usuário; realce, snippets, análises locais | Esqueleto declarativo; LSP planejado |
| Depurador fonte a fonte | 1.1 proposta, opcional | Projeto técnico; não implementado |
| DB, rede, GUI, jogos, áudio, zonas de tempo, matemática avançada | Pós-1.0 | Planejamento; sem APIs públicas estáveis |

O kit principal deve compilar sem VS Code, Node.js, Python, gerenciador de pacotes remoto ou IDE comercial. A extensão do editor não é necessária para um programa Tatá funcionar. O pacote opcional com depuração não faz parte do orçamento essencial MET-08. Não criar múltiplos gerenciadores de dependências, formatos de fonte ou sistemas de tipos para esses módulos.

#### S09.1.2 Plano pedagógico

Uma pessoa começa com mostrar e ler, sem importar nada. Depois importa funções específicas. Por fim utiliza módulos próprios, tipos e detalhamento. As bibliotecas não exigem herança geral, configuração XML, contêiner de injeção de dependência, ponteiros, alocadores manuais ou callbacks de destruição. A API em português coincide com a API real: não existe tradução automática que altere o significado de palavras acentuadas. Um programa pode usar identificadores não acentuados próprios, mas o exportado oficial é grafado exatamente como no catálogo.

~~~tata
mostrar("Olá, Tatá!")
~~~

~~~tata
importar biblioteca.matemática como mat
numero: decimal = 81.0
mostrar(mat.raiz_quadrada(numero))
~~~

Saída esperada do segundo: 9.0 segundo representação decimal e formatação já estabelecidas (a semântica numérica é o valor 9; o texto deve seguir Etapa 04). Nenhum executável foi gerado.

### S09.2. Catálogo e contrato de módulos

#### S09.2.1 Interface canônica

Entregável legível por máquina: **Tata_Catalogo_Biblioteca_v0.9.0.json** (a mesma sequência de bytes de catalogo_biblioteca_v0.9.0.json dentro do kit). O catálogo tem 7 módulos importáveis, 120 assinaturas públicas (contando sobrecargas individualmente), 5 registros e 2 constantes públicas. Não conta operações do núcleo como exportações duplicadas.

Cada função registra id estável de catálogo dentro da edição, nome, lista ordenada de pares nome/tipo dos parâmetros, retorno, genéricos, conjunto de falhas recuperáveis e fatais próprias, potencial de alocação, classe de efeito e contrato. O id como biblioteca.matemática.mínimo#1 identifica uma assinatura no arquivo, não é sintaxe de fonte nem símbolo ABI. A associação do frontend ao catálogo deve comparar módulo lógico e tipos canônicos completos; a ordem dos ids não é critério de sobrecarga. As tabelas abaixo resumem o catálogo; o JSON discrimina cada assinatura.

Tipos primitivos, aliases (`inteiro`, `natural` e `decimal`), restrições de chaves de dicionário, inferência e conversões são os mesmos das etapas 03 e 05. A declaração de tipo qualificado usa o alias do módulo importado; em metadados, o nome totalmente qualificado biblioteca.tempo.Data é identidade nominal e não dispensa importação na fonte.

- Nomes predefinidos que já existem: console `mostrar`, `escrever`, `ler` e `ler_opcional`; `tamanho`/`tamanho_bytes`, conversões e opcionais, tipos e nomes protegidos. Não serão substituídos por versões concorrentes. Consultar as listas fechadas anteriores; este parágrafo não acrescenta predefinidos.
- Todas as sete entradas são módulos da edição 1.0, não classes globais.
- Uma biblioteca ausente retorna diagnóstico do compilador. Nenhum carregamento dinâmico de rede ou busca por grafia aproximada.
- A biblioteca oficial somente importa seu próprio namespace. Bibliotecas futuras listadas no catálogo não são importáveis na 1.0. Sem exportação vazia que simule recurso implementado.
- O chamador não poderá registrar uma função como intrínseca, criar um módulo próprio no namespace reservado ou alterar as declarações confiáveis apenas com `detalhar`.

#### S09.2.2 Resolução física e lógica

Preservar exatamente as duas raízes da Etapa 05:

1. Raiz local de fontes do projeto (no modo de pacote, uma vista única e imutável do projeto e dependências verificados).
2. Raiz local e exclusiva da biblioteca oficial associada ao kit conhecido.

Exemplo: `importar biblioteca.textos como tx` resolve biblioteca/textos.tata sob a segunda raiz; `importar exemplo.calculos.basico como calc` resolve exemplo/calculos/basico.tata sob a primeira raiz. A raiz não é definida pelo PATH ou por diretório pai encontrado por tentativa. Nome lógico coincide com caminho relativo, cada componente validado conforme a Etapa 05, NFC e XID da UCD 16.0, caixa exata, identidade física e política de colisões portáveis; o cabeçalho de módulo, se houver, deve corresponder. A extensão .tata permanece. A fonte de entrada não pode ser importada; somente módulos com declarações permitidas, sem código solto executado durante importação. Alias local é o último componente salvo `como`; exportação pública e regras contra ciclos e acesso a membros privados permanecem. Não importar arquivos por string, caminhos, extensões ou alias transitivo.

#### S09.2.3 Camada de implementação e segurança

A biblioteca oficial deve apresentar declarações e corpos em Tatá quando aplicável. Operações integrais implementáveis na própria linguagem preferencialmente usam funções comuns, não extensões de sintaxe. Para operações impossíveis ou inadequadas na linguagem segura (I/O Win32, codec, relógio, certas primitivas numéricas, caminho do runtime), a implementação futura pode utilizar rotinas internas vinculadas estaticamente. O frontend/IR resolve apenas um conjunto fechado de chamadas internas, em façades de fontes oficiais autenticadas como parte do kit (identidade do módulo, manifesto de arquivos, hash verificado, assinatura e ABI esperada). Emissão dessas operações é privilégio interno do compilador, não declaração de FFI acessível ao usuário. Uma fonte que imite o nome de um intrínseco, um caminho local chamado biblioteca ou um pacote com o mesmo prefixo não obtém esse privilégio. Falha de integridade do kit deve impedir a compilação, não aceitar o código modificado como confiável.

A separação é de implementação, não de linguagem: a chamada é verificada pelo mesmo frontend, tem a mesma semântica de passagem/retorno, efeitos e falhas, e baixa para a mesma IR canônica. A ABI interna segue o status explícito e a responsabilidade por slots e recursos da Etapa 08; código de biblioteca não lança exceção C++/Rust através dessa ABI. Toda operação intrínseca possui especificação, testes positivos e negativos, site de falha e mapa de origem. Não abrir FFI arbitrária, DLL externa ou plug-in executável na 1.0. Mudança na lista confiável exige revisão de segurança, nova versão do kit e testes de conformidade.

#### S09.2.4 Estratégia de ligação e custo

Compilar somente módulos alcançados e instâncias genéricas necessárias por tipos; especializar como Etapa 05, sem instanciar para todos os tipos possíveis. Gerar IR para as definições utilizadas, eliminar código e dados realmente inalcançáveis no vinculo (se não eliminarem efeitos observáveis). Incluir scanner, RC/COW, coletor de ciclos, tabelas de falha, reserva e runtime conforme efetivamente requeridos, com contrato de encerramento preservado; não remover indiscriminadamente por uma análise superficial de imports. Nenhuma biblioteca de rede/GUI é inicializada por importar matemática. Inicialização de módulo preserva regra de constantes avaliáveis já definida, não acrescenta executores de nível superior. Quando possível, ligar implementações privadas de forma estática, apenas código necessário, e depender das APIs do SO aprovadas. A emissão de metadata de inspeção/depuração deve ser separável do executável de lançamento sem apagar rastreabilidade exigida.

### S09.3. Contratos comuns

#### S09.3.1 Estado, propriedade e efeitos

Todas as funções de biblioteca obedecem à propriedade, vida, COW e scanner/descritores da Etapa 08. Retornos são valores Tatá, nunca endereços ou handles Win32. Lista/dicionário/registro com semântica de valor não compartilham mutação estrutural observável. Se um elemento é referência a objeto, a identidade definida pela Etapa 06 é preservada, sem clonagem profunda implícita. Otimização pode reaproveitar armazenamento único ou constante imortal se as provas de alias, vida, falhas e ordem permitirem. Descarte de temporário e rollback do slot em falha seguem a IR única.

Rótulos de efeito do catálogo: puro (sem efeito externo de negócio; ainda pode falhar ou alocar), ambiente (snapshot definido de processo), leitura/escrita (SO), relógio (observação de tempo). Um rótulo puro não autoriza supor totalidade, avaliação constante, especulação, duplicação ou reordenação de falhas e alocações observáveis. Na 1.0, funções comuns importadas não ampliam a gramática de expressões constantes; constantes de módulo públicas podem ser usadas conforme a Etapa 05. Não usar `detalhar` para desabilitar validação de UTF-8, limites, RC, tratamento de erros, validação de caminho ou integridade de pacote. Perfis de otimização não alteram os contratos.

O modo `erros.tratamento = explícito` verifica também os novos conjuntos de F recuperáveis conhecidos. Efeitos de entrada/saída e observações de relógio não são removidos quando o retorno é ignorado. Desenrolamento de falha recuperável/fatal e disciplina de limpeza continuam Etapa 08; limpeza interna ocorre pela implementação, recursos não são expostos como objetos. F0802 pode ser produzida pelo ingresso de chamada de acordo com a reserva de pilha; F0803 pode ocorrer na retenção/adaptação do site da chamada, separadamente do corpo. O catálogo de cada sobrecarga contém as falhas próprias do corpo (inclusive alocação/representação). Não interpretar conjunto vazio como ausência absoluta de falhas. Falhas de adaptadores são diagnosticadas em português; os erros do gerenciador/CLI são mensagens de ferramenta, não valores falha do programa.

#### S09.3.2 Falhas recuperáveis adicionadas ao catálogo

| Código | Mensagem-base em português | Aplicação |
|---|---|---|
| F0901 | Argumento fora do domínio desta operação. | Limites invertidos, raiz negativa, separador/alvo vazio, data/horário inválidos, calendário excedido |
| F0902 | Dados não representam texto Unicode válido. | UTF-8 estrito e nomes vindos do SO que não sejam escalares representáveis |
| F0903 | Caminho ou tipo especial não permitido. | Gramática de caminhos, reparse, dispositivo, remoto, impossibilidade de verificação segura |
| F0904 | Não foi possível realizar a operação local. | Acesso negado, erro de disco, ausência para operação que a exige, tipo comum incompatível, pasta não vazia |
| F0905 | Limite explícito de leitura excedido. | Leitura de bytes/texto e enumeração |
| F0906 | Relógio local indisponível ou fora do domínio. | Falha/inconsistência na leitura/conversão do relógio |

Os seis códigos são **recuperáveis**, representados pelo mesmo tipo selado falha e pacote ABI da Etapa 08. F0301 (estouro aritmético), F0305 (faixa/índice), os demais códigos preexistentes e as fatais F0801–03 mantêm significado. F0905 é uma decisão de limite de API, não substitui falha fatal em alocação. F0906 não significa que um relógio de parede não possa retroceder em razão de ajuste do SO. Os códigos são estáveis no contrato da edição; detalhes (parâmetro, operação, local no código, mensagem de SO traduzida/escapada na medida possível) são diagnóstico complementar, não condições para a lógica. Não oferecer captura de falhas fatais; elas seguem o encerramento de Etapa 08. Não usar mensagens como string de formato não confiável.

~~~tata
importar biblioteca.matemática como mat
tentar:
    mostrar(mat.raiz_quadrada(-1.0))
capturar erro:
    mostrar(erro.código, erro.mensagem)
~~~

Resultado esperado: F0901 capturada. Uma falha de recursos fatal tem precedência conforme especificação se ocorrer antes do cálculo.

### S09.4. Biblioteca essencial 1.0

As assinaturas exatas são dadas nas tabelas agrupadas e no catálogo. A notação T, K, V das tabelas é variável de tipo, não uma palavra reservada. As contagens incluem os tipos canônicos (aliases da Etapa 03 não geram sobrecargas adicionais). A biblioteca não inclui ordenação arbitrária de objetos por endereço, ponteiros, vistas com tempo de vida exposto, buffers globais nem conversões não verificadas.

#### S09.4.1 Matemática — biblioteca.matemática (48 assinaturas, 2 constantes)

Conjunto numérico N = inteiro8/16/32/64, natural8/16/32/64, decimal32/64; D = decimal32/64. O tipo efetivo é a sobrecarga selecionada pelo algoritmo de Etapa 05; não há conversão numérica lossy implícita.

| Função resumida | Sobrecargas | Contrato |
|---|---:|---|
| mínimo(a:N,b:N) -> N | 10 | Menor; empate devolve a |
| máximo(a:N,b:N) -> N | 10 | Maior; empate devolve a |
| limitar(valor:N,menor:N,maior:N) -> N | 10 | Valor dentro do intervalo inclusivo; menor > maior: F0901 |
| absoluto(valor:N) -> N | 10 | Magnitude; natural identidade; mínimo inteiro assinado sem magnitude representável: F0301 |
| raiz_quadrada(valor:D) -> D | 2 | Raiz arredondada ao mais próximo, empate ao par (RNE); negativo não zero: F0901 |
| piso(valor:D) -> D | 2 | Inteiro matemático menor ou igual, devolvido como D |
| teto(valor:D) -> D | 2 | Inteiro matemático maior ou igual, devolvido como D |
| arredondar(valor:D) -> D | 2 | Inteiro matemático mais próximo, empates ao par, devolvido como D |

Valores de entrada decimais são os válidos conforme Etapa 03. Nenhuma NaN/infinito é introduzida como valor Tatá. Em empate, mínimo/máximo preservam os bits de a; limitar devolve valor original se estiver dentro do intervalo (inclusive igualdade de zero), senão a borda correspondente. absoluto(-0.0) devolve +0.0; raiz_quadrada(-0.0) conserva -0.0. piso/teto/arredondar conservam o sinal do argumento quando o resultado é zero. O resultado decimal não sofre uma conversão intermediária para inteiro de largura limitada. O oráculo de raiz usa representação binária exata, pesquisa de números finitos positivos e o quadrado do ponto médio entre adjacentes, evitando tratar um arredondamento duplo como prova. A produção pode usar instrução nativa/LLVM com semântica comprovada e fallback necessário; não habilitar fast-math/FTZ/DAZ que mudem os valores permitidos, falhas, zeros ou arredondamento.

Constantes públicas decimal64: PI, bits 0x400921fb54442d18 (3.141592653589793); EULER, bits 0x4005bf0a8b145769 (2.718281828459045). São aproximações binárias definidas, não representações exatas das constantes matemáticas. Importar essas constantes não executa cálculo de runtime.

Trigonometria, exp/log, funções especiais, distribuição aleatória e matrizes ficam para biblioteca.matemática_avançada. Não expor função com tolerância ou arredondamento indefinido só para completar uma API grande. RNG interno do runtime e F0806 não constituem gerador aleatório público.

#### S09.4.2 Textos — biblioteca.textos (14 assinaturas)

Texto = sequência de escalares Unicode válidos, representada com UTF-8 conforme Etapa 03. Comparação exata e ordem por escalar, não bytes interpretados em página de código, não locale de Windows, não grafema. Índices em escalares base 0; byte é unidade diferente. O texto não é normalizado implicitamente (NFC dos identificadores não se aplica ao conteúdo). Nenhuma função poderá modificar a string recebida em outro alias.

| Função | Contrato |
|---|---|
| começa_com(valor:texto,busca:texto) -> booleano | Prefixo exato |
| termina_com(valor:texto,busca:texto) -> booleano | Sufixo exato |
| contém(valor:texto,busca:texto) -> booleano | Subsequência exata |
| localizar(valor:texto,busca:texto) -> opcional[natural64] | Primeiro índice base 0; ausente quando não encontra |
| recortar(valor:texto,início:natural64,quantidade:natural64) -> texto | Intervalo [início,início+quantidade) verificado matematicamente; F0305 fora do limite |
| substituir(valor:texto,alvo:texto,novo:texto) -> texto | Alvo não vazio; ocorrências sem sobreposição da esquerda para direita, não reexaminar texto produzido; F0901 alvo vazio |
| dividir(valor:texto,separador:texto) -> lista[texto] | Separador não vazio, não sobrepor, incluir campos vazios nas duas bordas e no meio; F0901 se vazio |
| juntar(itens:lista[texto],separador:texto) -> texto | Inserir separador somente entre itens; lista vazia -> texto vazio |
| aparar(valor:texto) -> texto | Remover apenas White_Space Unicode 16.0 das duas bordas |
| maiúsculas(valor:texto) -> texto | Mapeamento completo padrão UCD16, incluindo expansão/contexto |
| minúsculas(valor:texto) -> texto | Idem minúsculas, independente de localidade |
| normalizar_nfc(valor:texto) -> texto | NFC explícita UCD16 |
| codificar_utf8(valor:texto) -> lista[natural8] | Bytes UTF-8 exatos |
| decodificar_utf8(dados:lista[natural8]) -> texto | Decodificar estritamente; F0902 dados inválidos |

Busca vazia: começa_com, termina_com e contém são verdadeiro; localizar retorna presente(0). recortar aceita quantidade zero inclusive exatamente no fim. Validação de soma usa inteiros matemáticos/checagem que não sofre wrap. A codificação/decodificação preserva NUL e U+FEFF como dados, não elimina BOM, não troca CRLF por LF ou bytes inválidos por substituto. A lista contém bytes comuns, não ponteiro. A definição Unicode 16.0 de White_Space consiste U+0009..000D, 0020, 0085, 00A0, 1680, 2000..200A, 2028, 2029, 202F, 205F, 3000. Case conversion usa UCD completa e SpecialCasing padrão, não uma tabela parcial de ASCII; o alvo de dados da edição é congelado na 16.0. Alterar a versão Unicode é uma decisão explícita de compatibilidade. O adaptador Python validado neste kit usou UCD 15.0.0, e por isso não valida a totalidade da edição 16.0. Formatar texto por grafema, collation dependente de idioma e regex ficam para versões futuras, sem redefinir igualdade.

~~~tata
importar biblioteca.textos como tx
partes = tx.dividir("Tatá;Brasil;", ";")
mostrar(tx.juntar(partes, " | "))
~~~

Saída esperada: Tatá | Brasil | seguido de espaço final, porque o campo após o último ponto e vírgula é vazio.

~~~tata
importar biblioteca.textos como tx
s = "e\u{301}"
mostrar(s == "é")
mostrar(tx.normalizar_nfc(s) == "é")
~~~

Esperado: falso, verdadeiro em linhas distintas. Nenhuma alteração implícita no texto s.

#### S09.4.3 Coleções — biblioteca.coleções (18 assinaturas)

| Função | Contrato |
|---|---|
| inverter[T](itens:lista[T]) -> lista[T] | Ordem inversa |
| concatenar[T](a:lista[T],b:lista[T]) -> lista[T] | a seguido de b; T comum segundo regras de genéricos/invariância |
| fatiar[T](itens:lista[T],início:natural64,quantidade:natural64) -> lista[T] | Faixa verificada, nova lista por valor |
| chaves[K,V](mapa:dicionário[K,V]) -> lista[K] | Snapshot ordem de inserção |
| valores[K,V](mapa:dicionário[K,V]) -> lista[V] | Snapshot ordem de inserção |
| pares[K,V](mapa:dicionário[K,V]) -> lista[tupla[K,V]] | Snapshot ordem de inserção |
| ordenar(itens:lista[N]) -> lista[N] | 10 sobrecargas numéricas |
| ordenar(itens:lista[texto]) -> lista[texto] | Ordem exata de escalares |
| ordenar(itens:lista[caractere]) -> lista[caractere] | Ordem escalar |

Todas retornam valores não mutantes; elementos referência mantêm identidade e respeito a RC/COW. Operação de fatiar usa a mesma regra de recortar (F0305). Dic. tem somente as chaves admissíveis nas Etapas 03/08; igualdade/hash e ordem de inserção não mudam pela biblioteca. chaves/valores/pares devem refletir respectivamente o mesmo percurso lógico da coleção fornecida. Ordenação é crescente, estável inclusive zeros decimais que comparem iguais; não aceitar booleano, classe ou interface como ordenável implicitamente. Implementação inicial recomendada: mergesort estável com buffer proporcional ao número de elementos, checagem de capacidade/custo antes de utilizar, comparador puro já definido para tipos canônicos; variantes de ordenação só se preservarem estabilidade, sem comparar endereço de alocação. Ordenação não expõe comparador de primeira classe na 1.0. Complexidade de referência O(n log n) comparações para ordenar, O(n) elementos adicionais; não se declara desempenho medido. Chamadas genéricas reutilizam monomorfização e limites de Etapa 05.

~~~tata
importar biblioteca.coleções como col
original = [3, 1, 2]
ordenada = col.ordenar(original)
mostrar(original, ordenada)
~~~

Esperado: original [3, 1, 2], ordenada [1, 2, 3]. A formatação de mostrar permanece Etapa 04.


#### S09.4.4 Caminhos — biblioteca.caminhos (8 assinaturas)

Distinguir texto de caminho, caminho lexicalmente válido e objeto local existente. Normalizar não prova contenção física. A normalização de caminhos difere da normalização Unicode de texto e da política de identidade de módulos/pacotes.

| Função | Resultado |
|---|---|
| normalizar(caminho:texto) -> texto | Forma lexical canônica |
| nome(caminho:texto) -> texto | Último componente normal, ou vazio quando não há |
| pai(caminho:texto) -> opcional[texto] | Pai lexical quando há componente final normal; ausente nos demais casos |
| extensão(caminho:texto) -> texto | Sufixo após último ponto não inicial do nome, sem ponto; vazio se não há |
| é_absoluto(caminho:texto) -> booleano | verdadeiro se drive absoluto válido, falso se relativo válido |
| juntar(base:texto,parte:texto) -> texto | Parte relativa sem segmento ..; normaliza |
| absoluto(caminho:texto) -> texto | Absoluto lexical via diretório inicial capturado |
| diretório_inicial() -> texto | Caminho inicial capturado |

**Perfil restrito 1.0, lexical.** Aceitar caminho relativo não vazio ou absoluto na forma de letra ASCII A–Z/a–z, dois pontos e separador. Aceitar barras / e \ como separadores; emitir \ e maiúscula ASCII para a letra do drive. Colapsar separadores consecutivos depois da raiz, remover segmentos . e resolver .. cancelando componente anterior normal; relativo pode conservar pais iniciais, absoluto não pode subir além da raiz. Relativo sem componentes após normalizar torna-se ".". nome devolve "" na raiz, no caminho "." ou quando o último segmento é ".."; pai de "arquivo.txt" é presente("."). A extensão de ".perfil" é vazia e a de ".perfil.txt" é "txt". Não alterar caixa/normalização dos demais componentes.

Rejeitar vazio, NUL, controles Cc e bidi U+061C, U+200E/U+200F, U+202A..202E, U+2066..2069; caracteres Win32 proibidos (< > : " | ? *), separador como dado de componente, componentes terminados em ponto/espaço, nomes de dispositivo CON/PRN/AUX/NUL/COM1–9/LPT1–9 (incluindo índices sobrescritos ¹²³), CONIN$, CONOUT$, CLOCK$ e extensões desses nomes. Rejeitar UNC, namespace de dispositivo/estendido, caminho enraizado sem drive, relativo a drive ("C:foo"), ADS e objetos especiais. Perfil 1.0: entrada e saída de caminho até 240 unidades UTF-16, componente até 255; comprimentos aferidos antes de acesso e forma final. Limitação deliberada, não limite geral do Windows. Unicode representável em UTF-16 sem substituição; não transformar nomes por casefold/NFC como conteúdo. A verificação física continua necessária. Módulos/pacotes seguem regras próprias mais estritas.

`juntar` rejeita parte contendo qualquer segmento .. antes da normalização, ainda que cancelável. Não promete contenção física. `absoluto` resolve relativo contra snapshot de diretório de trabalho capturado na entrada do processo, sem consultar cwd mutável repetidamente. Absoluto já válido independe do snapshot. Sem chdir público. Falha de obtenção de base/localidade F0904; fora do perfil F0903. O snapshot não garante continuidade da existência da pasta.

~~~tata
importar biblioteca.caminhos como cam
caminho = cam.juntar("dados", "relatório.txt")
mostrar(cam.nome(caminho))
mostrar(cam.extensão(caminho))
~~~

Esperado: relatório.txt, txt. Nenhum arquivo é aberto.

#### S09.4.5 Arquivos e pastas — biblioteca.arquivos (11 assinaturas) e biblioteca.pastas (5 assinaturas, 1 registro)

Operações síncronas, locais, sem streams/handles públicos na 1.0. A API pode acessar caminhos locais fora da pasta do projeto se autorizada pelo SO e pelo perfil seguro; segurança de memória não é sandbox de programas. Compilador, gerenciador e extensão têm restrição separada de raízes confiáveis. Sem UNC/drive de rede, dispositivos, pipes nomeados, streams alternativos ou reparse points na API essencial. Console mantém adaptador específico das Etapas 04/08.

| Arquivos | Retorno |
|---|---|
| ler_bytes(caminho:texto) / ler_bytes(caminho:texto,limite:natural64) | lista[natural8] |
| ler_texto(caminho:texto) / ler_texto(caminho:texto,limite:natural64) | texto |
| criar_bytes(caminho:texto,dados:lista[natural8]) | vazio |
| criar_texto(caminho:texto,dados:texto) | vazio |
| escrever_bytes(caminho:texto,dados:lista[natural8]) | vazio |
| escrever_texto(caminho:texto,dados:texto) | vazio |
| existe(caminho:texto) | booleano |
| tamanho_em_bytes(caminho:texto) | natural64 |
| remover(caminho:texto) | booleano |

| Pastas | Retorno |
|---|---|
| existe(caminho:texto) | booleano |
| criar(caminho:texto) | booleano |
| remover_vazia(caminho:texto) | booleano |
| listar(caminho:texto) / listar(caminho:texto,limite:natural64) | lista[Entrada] |

Entrada é registro público comum, identidade biblioteca.pastas.Entrada, campos em ordem: nome:texto, tipo:texto, bytes:opcional[natural64]. listar produz nome real de componente, tipo "arquivo"/"pasta"/"especial"; bytes presente para arquivo regular de tamanho observado, ausente nos demais. Usuário pode criar/mudar o próprio valor conforme Etapa 06; não constitui prova sobre tipo físico.

**Leitura:** padrão 64 MiB (67.108.864 bytes) ou limite explícito dado em bytes. Verificar matemática antes/durante a leitura, inclusive crescimento: se exceder limite, F0905 e nenhum prefixo de sucesso. Limite zero permite só vazio. Não confundir falha fatal de alocação com limite de domínio. EOF válido conclui retorno, erro F0904. ler_texto valida UTF-8 completo (F0902); BOM, CRLF, NUL conservados, sem ANSI/heurística/substituição. tamanho_em_bytes é tamanho observado, não garantia de leitura seguinte. Usar buffers limitados, contagem checked. Não prometer snapshot consistente diante de alteração concorrente.

**Criação e escrita:** criar_* exige destino inexistente, criação exclusiva do SO; F0904 se ocupado, sem truncar. escrever_* declara intenção de sobrescrever/truncar ou criar regular; validar representação dos dados/tamanhos/destino *antes* do efeito destrutivo. Sem seguir links. Checar cada escrita/progresso/conclusão e falhas detectáveis de flush/close conforme ABI. Sucesso significa dados entregues ao adaptador, não persistência física. Operação não transacional: falha, encerramento ou interrupção depois de iniciar podem deixar arquivo novo/truncado/parcial. Explicar no diagnóstico e manual; capturar/detalhar não desfazem I/O. Escrita atômica/append ficam para edição futura; preservar backups de dados importantes. Não criar pais automaticamente.

**Estatísticas e remoção:** existe de arquivo só regular, de pasta só comum. Ausência/tipo comum diferente -> falso; especial -> F0903; permissão/IO -> F0904, não falso. criar pasta um componente, pai verificado existente; verdadeiro se criada, falso para pasta comum existente, erro para outro tipo. remover regular/remover_vazia pasta comum retornam verdadeiro quando efetuadas, falso se ausente; tipo comum incorreto, ocupação/inacessibilidade/pasta não vazia -> F0904. Nunca remover raiz/drive, ponto de montagem, link ou recursivamente. Operação de exclusão sobre identidade obtida por handle validado, não "testar nome, depois apagar outro". Aceitação depende de validação Win32.

**Listagem:** pasta comum, não recursiva, padrão 100.000 entradas ou limite explícito; zero aceita vazia. Excluir '.' e '..'. Coletar até limite; se exceder, F0905 sem resultado parcial. Ordenar por sequência escalar de nomes; especiais são relatados sem seguir/abrir/confiar. Snapshot não atômico; não promete existência posterior. Converter UTF-16 do SO estritamente; nome não representável como texto -> F0902; falha de enumeração/metadata -> F0904. Não usar tamanho de especial como regular.

##### S09.4.5.1 Fronteira Windows e contenção real

Implementação nativa **deve** verificar volume local, tipos de todos os componentes efetivamente atravessados, ausência de redirecionamento/reparse, permissões, identidade de handles e limites. Conversão UTF-8/UTF-16 por comprimento; funções W. Não basta prefix match/realpath e posterior acesso; FILE_FLAG_OPEN_REPARSE_POINT em CreateFileW isolado não soluciona intermediários/renomes. O adaptador precisa de resolução baseada em handles e identidade física, travessia verificada e bloqueio/checagem de condições concorrentes suficientes para garantir operação na mesma entidade. Exigência também para criação/deleção. CreateFileW e SetFileInformationByHandle são bases a investigar, não prova de ausência de TOCTOU. Poderá restringir FS/volumes/configurações suportados quando não puder verificar a garantia; emitir F0903, bloquear, sem fallback inseguro. Hard links/case físico, ACL, share flags, aliases e volumes devem ser avaliados com a política de segurança pertinente. Não assumir que normalização lexical ou teste virtual resolve NTFS. Compilador/import/cache requer identidade e política de nomes ainda mais estritas. 

Recursos/handles internos pertencem a slots vivos e serão fechados em todo caminho definido (sucesso, falha recuperável, fatal controlada) por rotinas de limpeza não arbitrárias, sem exposição a código autoral. Close falho reporta/conserva falha primária conforme Etapa 08; encerramento abrupto não promete cleanup da linguagem. Provas de identidade e permissões do SO independem da segurança de memória. O sistema de arquivos de referência é **virtual em memória**, com caminhos, tipos, contador de aberturas/fechamentos e falhas injetadas; não invoca Win32 nem replica aliases, reparse/rename concorrentes ou ACL. Testes reais Win32 são bloqueadores.

~~~tata
importar biblioteca.arquivos como arq
tentar:
    arq.criar_texto("notas_tata.txt", "Olá, Tatá!")
    mostrar(arq.ler_texto("notas_tata.txt", 1024))
capturar erro:
    mostrar(erro.mensagem)
~~~

Esperado se diretório local seguro gravável e destino novo: Olá, Tatá!. Executar de novo com mesmo destino produz falha recuperável, sem sobrescrever. Sem execução real. 

~~~tata
importar biblioteca.pastas como pas
tentar:
    entradas = pas.listar(".", 1000)
    para item em entradas:
        mostrar(item.nome, item.tipo)
capturar erro:
    mostrar(erro.código)
~~~

#### S09.4.6 Datas e horários — biblioteca.tempo (16 assinaturas, 4 registros)

Gregoriano proléptico de 0001-01-01 a 9999-12-31. Horário UTC, sem segundos intercalares; horário local, timezone/DST, calendário alternativo e locale ficam para depois. Bissexto: ano divisível por 4 e não por 100, salvo divisível por 400. 12 meses, dias em intervalos próprios. Hora 0..23, minuto/segundo 0..59, nanosegundos 0..999.999.999.

Tipos públicos nominais do módulo, registros comuns (campos públicos em ordem):

| Tipo | Campos |
|---|---|
| Data | ano:inteiro32, mês:inteiro32, dia:inteiro32 |
| Horário | hora:inteiro32, minuto:inteiro32, segundo:inteiro32, nanossegundos:natural32 |
| Instante | segundos:inteiro64, nanossegundos:natural32 |
| DataHoraUTC | data:Data, horário:Horário |

Instante usa epoch 1970-01-01T00:00:00Z; segundos com piso para valores negativos, fração não negativa. -1 s + 500.000.000 ns = meio segundo antes da época. Exigir domínio civil em cada conversão/operação. Registros podem ser construídos/mudados normalmente, não têm tag oculta "validado"; revalidar cada consumidor. Data inválida é valor de memória seguro, mas fora do domínio das operações de calendário; data_válida é total para Data bem tipada. Sem novo tipo fundamental selado.

| Função | Retorno e regra |
|---|---|
| data(ano:inteiro32,mês:inteiro32,dia:inteiro32) | Data validada |
| horário(hora:inteiro32,minuto:inteiro32,segundo:inteiro32) / horário(...,nanossegundos:natural32) | Horário validado, fração padrão 0 |
| é_bissexto(ano:inteiro32) | booleano; ano no domínio |
| data_válida(valor:Data) | booleano |
| adicionar_dias(valor:Data,dias:inteiro64) | Data; soma matemática e domínio final |
| dias_entre(a:Data,b:Data) | inteiro64, b − a |
| de_utc(data:Data,horário:Horário) | Instante |
| para_utc(valor:Instante) | DataHoraUTC |
| somar_segundos(valor:Instante,segundos:inteiro64) | Instante, fração preservada |
| agora_utc() | Instante do relógio civil UTC do SO |
| monotônico_ns() | natural64, duração desde primeira leitura válida |
| formatar_data(valor:Data) | texto ASCII AAAA-MM-DD |
| analisar_data(valor:texto) | opcional[Data] |
| formatar_utc(valor:Instante) | texto ASCII AAAA-MM-DDTHH:MM:SS.nnnnnnnnnZ |
| analisar_utc(valor:texto) | opcional[Instante] |

F0901 para domínio inválido, exceto data_válida (falso), analisar_data/utc (ausente). Parsing estrito: dígitos ASCII, separadores/larguras fixos, T/Z maiúsculos, sem espaços, outros offsets, datas incompletas ou segundo 60. analisar_utc aceita fração omitida ou ponto com 1–9 dígitos, completa zeros à direita. formatar_utc sempre 9 dígitos de fração, não afirma precisão real de 1 ns. Checar aritmética, sem wrap, sem locale.

Adaptador Windows proposto: GetSystemTimePreciseAsFileTime, contador de 100 ns desde 1601-01-01. Diferença matemática de 116.444.736.000.000.000 unidades até epoch Unix; dividir com piso/resto não negativo por 10.000.000, resto ×100. Contador/domínio inválido -> F0906. Nenhuma consulta de rede/NTP da Tatá; relógio civil pode retroceder. monotônico_ns proposto usa QueryPerformanceCounter e QueryPerformanceFrequency, primeira leitura válida retorna zero. Fórmula piso((contador − início) × 1.000.000.000 / frequência), intermediários suficientemente largos/checked. Não misturar com UTC, não prometer resolução de 1 ns; frequência não positiva/inconsistente, resultado regressivo, falha ou saturação -> F0906. Comparar leituras do mesmo processo; não sincronizar entre processos/reinícios. Modelo utiliza contadores injetados, não hardware/Win32. Concorrência futura requer publicação/inicialização sincronizadas.

~~~tata
importar biblioteca.tempo como t
hoje = t.data(2024, 2, 28)
amanhã = t.adicionar_dias(hoje, 1)
mostrar(t.formatar_data(amanhã))
~~~

Esperado: 2024-02-29.

~~~tata
importar biblioteca.tempo como t
data = t.data(1970, 1, 1)
hora = t.horário(0, 0, 0)
instante = t.de_utc(data, hora)
mostrar(t.formatar_utc(instante))
~~~

Esperado: 1970-01-01T00:00:00.000000000Z.

~~~tata
importar biblioteca.tempo como t
d = t.Data(2023, 2, 29)
mostrar(t.data_válida(d))
~~~

Esperado: falso, pois registro não valida calendário.

#### S09.4.7 Resposta ao detalhamento

Exemplo de cobertura de falhas recuperáveis. Capturar cobre todas as recuperáveis do corpo; bloco interno decide propagar nova falha de saída. Não se captura fatal. Política da definição governa implementação, site rege adaptação/efeito contextual conforme 07.

~~~tata
importar biblioteca.arquivos como arq
detalhar(erros.tratamento = explícito):
    tentar:
        conteúdo = arq.ler_texto("notas_tata.txt")
        mostrar(conteúdo)
    capturar erro:
        detalhar(erros.tratamento = propagar):
            mostrar(erro.mensagem)
~~~

Análise interprocedural usa conjuntos declarados/derivados, inclui efeito residual de chamada indireta 08 e rejeita F conhecida não coberta. Inspeção mostra conversões, alocações, RC/COW, limpeza, efeitos externos e falhas de biblioteca; não oculta alocações internas relevantes. Contratos na IR antes da seleção de código nativo; nenhuma otimização substitui efeito por resultado fictício ou pula validação sem prova permitida.

---

### S09.5. Projeto e gerenciador de pacotes offline

Objetivos: código reutilizável sem rede, restauração exata de versões/conteúdos escolhidos, duas raízes preservadas, nenhuma execução automática na instalação, mensagens reproduzíveis. 1.0 não oferece registry remoto, faixas de versão, plug-ins nativos ou instalação de conteúdo desconhecido. Pacote é distribuição de fontes, não executável. Instalação/validação de pacote não certifica procedência, correção, licença ou segurança ao executar; código compilado pode realizar os efeitos permitidos pela linguagem.

#### S09.5.1 Projeto e manifesto

~~~text
meu_projeto/
    tata.projeto.json
    tata.trava.json
    fontes/
        principal.tata
        calculadora/
            operacoes.tata
    compilacao/
        ...
~~~

Arquivo avulso tem uma raiz de fontes explicitada pelo driver, por padrão diretório físico da entrada, respeitando DEC-89/90. Sem manifesto/lock obrigatório quando não usa pacotes. Com pacote, manifesto obrigatório, seleção explícita --projeto; não buscar manifesto subindo indefinidamente pais. Raiz de fontes relativa dentro do projeto; entrada .tata relativa à raiz. Saída/cache não importáveis. Exemplo:

~~~json
{
  "formato": 1,
  "nome": "meu_projeto",
  "versão": "0.1.0",
  "edição": "1.0",
  "alvo": "windows-x64",
  "raiz_fontes": "fontes",
  "entrada": "principal.tata",
  "dependências": []
}
~~~

Campos exatos/obrigatórios. formato é inteiro exatamente 1 (não booleano), edição "1.0", alvo "windows-x64". nome slug ASCII: letra minúscula a–z seguida de até 31 caracteres a–z, 0–9 ou sublinhado, não reservado/predefinido/dispositivo. versão: recorte restrito de SemVer, a.b.c com três números decimais não negativos, cada um até 9 dígitos, sem zero à esquerda salvo 0, pre-release/build, ^, ~, comparadores, curinga ou latest. Não inferir compatibilidade pela versão: sempre pin de versão/hash exatos.

raiz_fontes: componentes de identificador e caminho relativos válidos; entrada: caminho derivado de módulo com .tata, sem prefixo biblioteca. dependências: lista de objetos com id distinto, campos exatos id, versão, sha256. ID de pacote autor.nome, dois slugs, autor "biblioteca" proibido. Hash 64 caracteres ASCII hex minúsculos do arquivo .tatapacote inteiro. Sem hash ausente, path arbitrário, URL ou origem de rede no manifesto.

**Perfil JSON 1:** UTF-8 estrito sem BOM, objeto raiz, sem chave duplicada, escalares válidos sem substituto isolado, máximo 1 MiB, profundidade de valores até 32 incluindo objetos e chaves, números somente inteiros assinados 64 bits, sem NaN, infinito ou decimal. Chaves extras são erro em esquema fechado. Canonicalização para hash: ordenar chaves por sequência escalar em todos os objetos, preservar ordem dos arrays, separadores compactos ',' e ':', escalares diretamente quando JSON permite, escapes para aspas/barra invertida/controles (C0 com escapes curtos usuais, demais hex minúsculo com quatro dígitos), LF terminal, sem BOM; inteiro -0 torna-se 0. Não normalizar texto silenciosamente. Validar esquema antes do hash. Hash da trava congela manifesto canônico, não formatação da edição do usuário nem todas as fontes.

#### S09.5.2 Arquivo .tatapacote

Recorte estrito de ZIP local com apenas fontes/documentos.

~~~text
exemplo.calculos-1.0.0.tatapacote
    tata.pacote.json
    LICENCA.txt
    README.md          # opcional
    fontes/
        exemplo/
            calculos/
                basico.tata
~~~

Pastas da ilustração são componentes implícitos, não entradas ZIP de diretório. Campos de tata.pacote.json: formato 1, id, versão, edição, alvo, licença (metadado textual não vazio até 128 escalares), dependências (pins), arquivos (inventário de caminho relativo ZIP, tamanho em bytes, sha256 descomprimido). Excluir manifesto do próprio inventário. Mínimo um módulo .tata e LICENCA.txt não vazio após espaços. README.md opcional. Proibido arquivo arbitrário, DLL, executável, script de instalação, recurso binário ou fonte fora de "fontes/autor/nome/"; pelo menos um segmento adicional de módulo depois do prefixo do pacote. Fonte/documento devem decodificar UTF-8 estrito. Fonte também deve passar pelo lexer/parser e pela análise semântica no uso. Presença de texto de licença não é licença auditada. Manifesto exemplo do kit contém os hashes reais dos bytes de fixture.

#### S09.5.3 Limites e segurança do contêiner

| Limite v1 | Valor |
|---|---:|
| ZIP compactado | 64 MiB |
| Soma ZIP descompactado (inclui manifesto) | 128 MiB |
| Arquivo individual | 8 MiB |
| Manifesto/trava JSON | 1 MiB cada |
| Entradas ZIP | 4.096 |
| Caminho relativo | 180 unidades UTF-16, componente até 255 |
| Dependências únicas selecionadas | 256 |
| Profundidade DFS desde raiz direta | 128 arestas |
| Material de inventários descompactados no grafo | 512 MiB |

Usar aritmética checked; validar limites declarados e **reais** antes/durante descompressão, não alocar diretamente por alegação da metadata. Produção deve validar cabeçalhos local/central/fim do ZIP consistentes, offsets, CRC, não sobreposição, sem dados prefixados/sufixados não previstos ou interpretações conflitantes, orçamento de CPU/memória. Não aceitar ZIP64, multidisco, criptografia, comentários, extras, entrada de diretório, atributo link/reparse/não regular, flags além do bit UTF-8. Métodos stored/deflate. Nomes não ASCII exigem UTF-8 inequívoco e flag correspondente, sem fallback host. Manifesto e contêiner devem coincidir exatamente; rejeitar NUL, duplicações, extras/ausentes. Não usar extractall de arquivo recebido.

Caminho de ZIP relativo, "/" único separador; sem segmentos vazios, "."/"..", ":" ou "\", NUL, Cc/Cs/Cf, < > " | ? *, dispositivo DOS, componente acabado em espaço/ponto. Componentes NFC; módulos XID16, caixa exata e reservas da Etapa 05. NFC(casefold(componente)) é chave portátil **para detectar colisões e rejeitar**, não normalizar nome lógico ou resolver alias. Detectar folha/pasta homônima e colisões por irmão em árvore inteira. Validação não materializa caminho concatenado a diretório existente. Produção: staging novo local/privado, ACL e identidade comprovadas, sem reparse/alias, criar somente arquivos verificados, conferir conteúdo após gravação, publicar com mecanismo seguro do SO depois de todos os checks, evitar alteração entre validação/uso. Em dúvida, rejeitar; não usar fallback. Proibir execução de script, fonte, macro, tarefa, binário ou comando shell na instalação/validação/restauração. Pacote não altera kit ou biblioteca oficial.

SHA-256 verifica integridade em relação a pin de origem confiável: não autentica autor, licença, código ou segurança de execução. Troca do conteúdo **e** do pin muda a confiança. Hash de kit só vale em relação a origem/manifesto confiável; assinatura de distribuição não implementada. Assinatura/cadeia de confiança futura; v1 exige seleção explícita arquivo/hash e nenhuma transferência automática. Limites máximos não são meta de memória; parser, descompressão e staging devem ser limitados/streaming quando possível, não copiar grafo inteiro em RAM de produção como o modelo.

Empacotamento determinístico dentro da mesma versão/ambiente do empacotador: entradas em ordem lexical, manifesto canônico, conteúdo exato, timestamps fixos 1980-01-01 00:00:00, atributos regulares fixados, versão/parâmetros de compressor fixados, sem metadata variável. Não exigir que versões distintas de deflate produzam mesmos bytes. O digest real do artefato distribuído prevalece. Modelo zipfile em memória não valida rigorosamente todos headers locais/flags/variantes, staging real, UCD16 nem operações concorrentes; isso permanece requisito. Nenhuma extração de pacote de usuário realizada.

#### S09.5.4 Cache local, resolução e trava

Cache por SHA-256, por usuário/kit, em diretório explicitamente controlado. instalar aceita arquivo local/hash esperado, valida e inclui cópia por digest no cache, sem alterar projeto. adicionar usa pin/arquivo já conferido, valida id/versão do manifesto e atualiza projeto/trava explicitamente. Um hash diferente para mesmo id/versão nunca substitui bytes antigos; pode coexistir no cache, não pode ser ambos selecionados no mesmo grafo.

Algoritmo normativo:

1. Validar projeto, obter pins diretos.
2. DFS por id lexical; consultar apenas artefato local daquele hash, revalidar bytes/id/versão/edição/alvo/inventário/limites. E0905 ausente; E0904 bytes alterados.
3. Só uma seleção id/versão/hash por id. Se outra aresta exigir versão ou hash diferente, E0906 com cadeias conflitantes. Sem seleção automática de maior versão, troca de pin ou acesso à rede.
4. Rejeitar ciclo, excesso de profundidade, contagem ou expansão. Ordem topológica determinística: dependência antes de consumidor, raízes e arestas visitadas lexicalmente.
5. No uso, montar identidade de módulos, verificar colisões, imports, fontes e aplicar análise semântica completa; pacote sintático não prova tipagem ou conformidade.
6. Produzir tata.trava.json no mesmo perfil JSON, campos exatos: formato=1, edição, alvo, projeto_sha256 (manifesto canônico), kit_sha256 (identidade exata verificada do manifesto do kit), biblioteca_sha256 (identidade de conteúdo oficial, manifesto e hashes de arquivos), ordem (ids topológicos), pacotes (ordenados por id; campos id, versão, sha256, dependências como ids ordenados).
7. Restauração recomputa resolução e exige igualdade estrutural **tipada e exata** com trava. Divergência E0907; requer ação explícita resolver para atualizar, não apagar/reescrever por conta própria. Build com projeto usa restauração. Lock ausente/desatualizado falha; novo gera trava mesmo sem dependências.
8. Lock congela grafo/ambiente, não fontes editáveis nem todos os fatores de binário. Registrar adicionalmente digest de snapshot de fontes, perfil/flags, ferramenta; reproduzir binário exige validação própria.

Modelo implementa DFS, comparação de bytes JSON canônicos da trava sobre objetos de cenário (true não é 1), verificação e overlay em mapas de memória. Produção deve também validar o perfil JSON e esquema/tipos fechados da trava antes de comparar, rejeitando metadados desconhecidos. Alteração de manifesto+trava não é transação atômica de dois arquivos no Windows: preparar candidatos, preservar anteriores, revalidar hashes do estado inicial, gravar staging e usar publicação individual segura com diário/marker de transação. Retomada detecta marcador/par misto ou hash incompatível e exige recuperação explícita ou reversão segura; sem build do par misturado. Não substituir edição concorrente nem destruir versão anteriormente válida. Não coletar cache automaticamente durante build/restauração. Remover cache requer ação explícita, não apaga fontes de projeto.

#### S09.5.5 Integração com módulos

Não acrescentar terceira raiz ou procura alternativa. Build com pacote monta a vista única imutável da primeira raiz, a partir de projeto e fontes verificadas de dependências, por staging novo seguro ou snapshot equivalente. Mesmos nomes lógicos/caminhos da Etapa 05; biblioteca fica na segunda raiz. Pacote autor.nome ocupa todo prefixo autor.nome e descendentes, projeto não pode ocupar essa região enquanto pacote selecionado. Detectar todas as colisões portáveis/físicas, folha/pasta, duplicação e entrada. Não buscar no cache, pasta de compilação, PATH, raiz de usuário ou outro diretório de pacote como terceira raiz.

- Projeto importa módulos próprios, exportações públicas de dependências diretas declaradas e biblioteca oficial.
- Pacote importa seus próprios módulos, exportações públicas de suas dependências diretas declaradas e biblioteca oficial. Nunca importa módulos do projeto consumidor; não importa dependência transitiva sem pin direto. Se consumidor precisa nomear tipo de outro pacote, deve declará-lo diretamente.
- Visibilidade e aliases das Etapas 05/06; sem reexportação automática. Parser confere cabeçalhos/imports e rejeita ciclo de módulos além de ciclo de pacotes; importação da entrada proibida. Pacote contém módulos com declarações, não programa com código solto.
- Fixar snapshot para análise/link; revalidar origem ou usar vista imutável verificada. O executável final não reconsulta cache na execução nem carrega pacote via rede.
- Programa simples não precisa de manifesto, classe, main ou estrutura de projeto.

Exemplo módulo de pacote (fontes/exemplo/calculos/basico.tata dentro do ZIP):

~~~tata
módulo exemplo.calculos.basico
público função dobro(n: inteiro) -> inteiro:
    retornar n * 2
~~~

Consumidor (com dependência declarada e restaurada):

~~~tata
importar exemplo.calculos.basico como calc
mostrar(calc.dobro(5))
~~~

Esperado: 10. projeto_exemplo do kit contém essas fontes, .tatapacote, manifesto e trava **de fixture**, com hash real do pacote, identidade de kit fictícia e hash de biblioteca do catálogo usado no modelo, não de kit compilador real. Não executar com esses hashes como instalação futura; nenhuma compilação/exe Tatá disponível.

### S09.6. Interface de linha de comando (driver único)

Nome de comando padrão tata (tata.exe no Windows); somente interface proposta. A grafia de CLI/flags é ASCII minúscula em português para facilitar terminais e scripts; a fonte Tatá continua PT-BR com acentuação exata. Sem interpretação de shell pelo driver, argumentos recebidos como vetores, caminhos com espaços suportados por citação do shell invocador. Trabalho da CLI, editor e gerenciador local em componentes do mesmo driver em Rust, reutilizando frontend, verificador de módulos, catálogo e diagnósticos. Sem segundo compilador.

#### S09.6.1 Comandos iniciais

| Comando | Contrato |
|---|---|
| tata --versao, tata --ajuda | Informações PT-BR, versões de kit/edição/backend, ajuda; nenhum efeito de compilação |
| tata novo PASTA [--nome NOME] | Cria projeto novo com entrada, manifesto e trava de identidade real do kit, sem overwrite |
| tata analisar ENTRADA ou --projeto MANIFESTO | Análise léxica/sintática/semântica, segurança, validação de dependências; nenhuma geração/execução |
| tata compilar ENTRADA ou --projeto MANIFESTO | Analisar, baixar IR verificada, gerar COFF e vincular PE x64; não executar |
| tata executar ENTRADA ou --projeto MANIFESTO | Compilar por procedimento seguro e iniciar explicitamente executável próprio |
| tata inspecionar ENTRADA ou --projeto MANIFESTO | Manter contrato 07 de IR, explicações e fases |
| tata formatar ARQUIVO [--gravar ou --verificar] | Por padrão fonte formatada em stdout; não executar |
| tata pacotes SUBCOMANDO | Administrar pacotes locais, ver abaixo |
| tata servidor --lsp | Servidor local stdio planejado para editor, sem escuta remota |
| tata depurar --dap | Futuro adaptador DAP local, não presente na 1.0 |
| tata testar | Executor de suíte de projeto planejado além do núcleo inicial; não descarta suíte de conformidade do compilador |

ENTRADA é caminho de fonte avulsa; --projeto aponta exatamente para tata.projeto.json do projeto. São mutuamente exclusivos. --raiz DIRETORIO para entrada avulsa permite raiz explícita, senão pasta física da entrada; no projeto, raiz vem do manifesto e --raiz não é aceito. Resolver com mesmas regras da Etapa 05, conferir identidade física da entrada e raiz (não iniciar se impossível). novo exige destino inexistente, nome de manifesto válido (pode derivar de nome de pasta válido ou requerer --nome), staging novo e publicação segura; não adaptar pasta existente nem sobrescrever. Template minimalista sem main, sem classes, dependências [], trava do kit real, fonte mostrar("Olá, Tatá!") e diretório de compilação quando necessário.

compilar: --saida CAMINHO.exe opcional; padrão avulso pasta compilacao da raiz com nome do arquivo de entrada sem extensão mais .exe, projeto compilacao/manifesto.nome.exe sob raiz de projeto. Saída deve estar segura, em destino explícito/derivado local, extensão .exe; nunca colidir com fonte, biblioteca, kit, pacote, manifesto ou trava, nem confiar em caminho reparse. Não substituir arquivo existente por padrão; --substituir autoriza apenas aquele artefato local verificado, não entrada ou outros arquivos. Usar temporário novo em staging, montar/verificar resultado de link, publicar somente depois de sucesso. Falha nunca deixa novo .exe aparentemente válido, nem apaga executável anterior válido; registrar o artefato não atualizado. Não modificar código-fonte em compilar/analisar/inspecionar. Sem download ou invocação de compilador arbitrário pelo PATH; dependências/ferramentas do kit vêm de manifesto confiável.

--alvo windows-x64 (padrão e único inicialmente) e --perfil desenvolvimento|lancamento aplicáveis a analisar/compilar/executar/inspecionar quando pertinente. Desenvolvimento (padrão) prefere otimização equilibrada e metadata de origem; lançamento prefere velocidade e permite remover metadata de depuração separada, preservando verificações/semântica. Perfis selecionam mapa raiz de `otimização` conforme a Etapa 07 (DEC-144); valores automáticos restantes da Etapa 07 e políticas locais continuam. Não traduzir essas preferências em fast-math ou "segurança desligada"; `otimização = nenhuma`, verificações manter, layout/armazenamento exigido e demais políticas estritas são honradas ou rejeitadas com E0706. Perfis não garantem igualdade de tempo, memória, posição física, efeitos do ambiente ou disponibilidade de recurso, apenas equivalência definida.

executar é assentimento expresso ao início do programa. Compilar de snapshot em saída privada nova (não reaproveitar exe antigo após falha); passar diretório de trabalho local explícito (raiz do projeto/entrada por padrão), stdin/stdout/stderr apropriados e ambiente autorizado. Sem iniciar por abrir, salvar, formatar, restaurar, analisar ou inspecionar arquivo. Não construir command line concatenando metacaracteres para shell; processo por caminho verificado e argumentos escapados conforme ABI de criação do SO. Sem API de argumentos de programa acrescentada nesta etapa; opção de repassar argumentos só quando semântica for especificada futuramente. Retorno do processo principal preservado conforme tabela de saída; stderr de ferramenta separado de stdout do programa.

inspecionar mantém exatamente a interface das Etapas 01/07:
 
~~~text
tata inspecionar programa.tata
tata inspecionar programa.tata --formato json
tata inspecionar programa.tata --fase semantica --formato json
tata inspecionar programa.tata --fase plano
tata inspecionar programa.tata --fase otimizada
~~~

Fases e schema de inspeção da Etapa 07, não um relatório inventado a partir de fonte superficial. Se fase solicitada não disponível/reprovada, diagnóstico, não resultado simulado. No modo projeto acrescentar --projeto em vez de arquivo. Inspeção não executa programa; aplicar análise e pipeline efetiva conforme fase.

#### S09.6.2 Operações de pacote (CLI planejada)

| Subcomando | Efeito e requisitos |
|---|---|
| tata pacotes empacotar PASTA --id AUTOR.NOME --versao A.B.C --licenca TEXTO --saida ARQUIVO.tatapacote | PASTA tem fontes/autor/nome/..., LICENCA.txt, README.md opcional; manifesto/pins de empacotamento explícitos. Conferir fontes e contrato; escrever novo pacote local, não instalar. |
| tata pacotes instalar ARQUIVO.tatapacote --sha256 HASH | Verificar digest/pacote, cache local por hash; não mudar projeto |
| tata pacotes adicionar ID --versao A.B.C --sha256 HASH --projeto MANIFESTO | Requer arquivo já no cache, selecionado explicitamente; preparar pins+resolução, publicar manifesto/trava de modo recuperável |
| tata pacotes resolver --projeto MANIFESTO | Recalcular trava com pins do manifesto, somente local, atualização explícita |
| tata pacotes restaurar --projeto MANIFESTO | Conferir trava exata e preparar vista/cache verificado, sem atualizar pins/trava |
| tata pacotes listar [--projeto MANIFESTO] | Mostrar inventário local verificado ou grafo do projeto e status; sem execução |
| tata pacotes remover --sha256 HASH | Remoção explícita somente artefato daquele digest de cache; não remove projeto/trava/arquivos de usuário; avisar que builds dependentes podem falhar |

empacotar recebe dependências exatas por opção repetível --dep ID@VERSAO#SHA256 (ausência implica nenhuma); '#' é caráter literal do argumento citado no shell externo. Validar mesma estrutura de pin. Nenhum subcomando aceita scripts de instalação, registry, URL de pacote, token remoto, atualização automática ou dependência não pinada. Empacotar escreve destino novo e não segue links; sucesso exige digest/hash verificável após publicação. Ações com estado mutável se serializam por lock local do cache/projeto; abandono/trava de processo detectável com recuperação explícita. Sem remover toda pasta de cache ou projeto por curinga. Um build não altera pins; adicionar/resolver são ações explícitas, atualizar uma versão equivale a escolher novo pin e resolver novamente (não "atualizar tudo"). Se incompatível, não commitar alteração.

#### S09.6.3 Diagnósticos, status e observabilidade

Mensagens educativas em português com código estável, fase, arquivo lógico e intervalo (linha/coluna escalar, base 1, regras de Etapa 02), trecho quando seguro, explicação, causa/cadeia, sugestão válida quando possível. Não expor caminho/dados secretos arbitrários; escapar controles, truncar por limites seguros, não executar mensagem. Erro em biblioteca oficial deve apontar origem da chamada e cadeia de definição sem mascarar. Código preexistente conserva significado; novos E são da ferramenta, separados de F de runtime.

| Código | Significado |
|---|---|
| E0901 | JSON, esquema, versão, ID, inventário/pin inválido |
| E0902 | Contêiner, entrada, nome, caminho ou encoding de pacote inválido |
| E0903 | Limite de contêiner/inventário excedido |
| E0904 | Hash, tamanho ou integridade de conteúdo/cache divergente |
| E0905 | Pacote requerido não localizado localmente; nenhuma tentativa de rede |
| E0906 | Conflito de seleção, identidade, ciclo ou limites do grafo |
| E0907 | Trava ausente, malformada/divergente ou par manifesto/trava incompleto |
| E0908 | Overlay, prefixo de módulo, autoridade de dependência ou entrada inválida |
| E0909 | Fonte não pode ser analisada/formatada com contrato exigido |
| E0910 | Posição/framing/protocolo de ferramenta inválido |
| E0911 | Invocação CLI inválida |
| E0912 | Ambiente/kit/backend ou operação local necessária indisponível |
| E0913 | Destino, conflito de gravação ou publicação segura impossível |

Erros de sintaxe/semântica e de módulo das etapas anteriores continuam relevantes e não são trocados por um genérico E0909. O modelo implementa subconjuntos E0901–10; E0911–13 são projeto da CLI futura. Exemplos de diagnósticos planejados (placeholders entre colchetes):

~~~text
E0905: O pacote exemplo.calculos@1.0.0 não está no cache local.
  Requerido por: demonstracao -> exemplo.calculos
  Nenhuma conexão foi tentada.
  Instale o arquivo .tatapacote de origem confiável com o hash do manifesto.

E0907: A trava não corresponde aos pins e ao kit atual.
  A compilação não foi iniciada; a trava foi preservada.
  Confira a mudança e execute tata pacotes resolver --projeto tata.projeto.json.
~~~

Por padrão diagnóstico humano em stderr, resultados estruturados ou fonte em stdout, não misturados. Opção --diagnosticos texto|json (somente comandos não protocolo; JSON um documento de envelope versionado em UTF-8 stderr, campos versão do schema, lista de códigos, severidade, mensagem, fase, intervalo/origem, notas; saída vazia de resultados no erro, exceção fluxo explícito de execução conforme programa). Não substituir --formato da inspeção por esta opção. Nenhum log extra em canal stdio de protocolo. Sem coleta de uso/telemetria. No modo interativo, solicitar somente ações explícitas; modo máquina sem prompts, status e motivo.

| Status dos comandos exceto executar | Contrato |
|---:|---|
| 0 | Sucesso (formatar --verificar: já conforme) |
| 1 | Fonte, manifesto, dependência, validação ou formato rejeitado; formatar --verificar: diferenças |
| 2 | Uso/flags inválidos |
| 3 | Ambiente, ferramenta/IO/publicação incompatíveis |
| 4 | Erro/invariante interna do driver (não sucesso) |

tata executar retorna 0,1,2,3 do exe conforme Etapa 08, se foi iniciado e terminou com status definido. Diferenciar falha do próprio comando: 64 uso inválido, 65 análise/build rejeitado, 69 ambiente/backend/publicação/criação de processo indisponível, 70 falha interna, 71 término abrupto/outro status do SO (diagnosticar valor bruto). Ctrl-C/encerramento externo pelo SO pode não permitir observação final do driver; não prometer código invariável. Status do exe preservam F e I anteriores. Não declarar que exit 0 atesta segurança, apenas conclusão do respectivo comando.

---

### S09.7. Formatador, editor e depurador

#### S09.7.1 Formatador conservador

Objetivo: estilo consistente e diffs pequenos, sem semântica alternativa. Referência: mesma gramática 0.8.0, lexer, regras de indentação e Unicode; implementação final usa CST/representação sintática que conserva tokens, comentários, locais e literal raw. Base de estilo: 4 espaços por nível, sem tabs na indentação, LF para novas linhas, uma quebra terminal em arquivo não vazio, espaços consistentes em operadores binários, após vírgulas e dois pontos de anotação e sem espaços desnecessários em delimitadores; preservar lexema de literais, identificadores, comentários (incluindo texto e ancoragem), ordem de imports e declarações. Não tornar comentário em string, alterar escapes ou grafia/accento para "corrigir" nome. Preservar BOM existente, não inserir novo. Não reordenar efeitos, aplicar refatoração, converter tipos ou reparar sintaxe inválida. Estilo não é regra adicional de aceitação semântica.

Pipeline: analisar fonte de entrada ou módulo na identidade correta; se sintaxe inválida, recusar gravação, explicar diagnóstico. Gerar candidatos por CST com trivia; preservar sequência/logical structure dos tokens, INDENTA/DESINDENTA/NOVA_LINHA/FIM conforme gramática, comentários e literais exatos; reanalisar candidato e comparar estrutura sintática e IR canônica sem posições na integração plena (mesmas autorizações, contratos e efeitos). Se não puder comprovar preservação, retornar erro ao invés de editar. Repetir formatação deve produzir exatamente mesmos bytes. Não exigir execução do programa. Fonte avulsa de módulo sem contexto deve permitir seleção explícita --modulo quando não for definida pela identidade do projeto; nenhuma tentativa de alterar interpretação. Modo default imprime saída, --verificar sem gravar retorna 0/1 conforme igualdade, --gravar explícito prepara arquivo temporário, valida caminho regular/identidade, compara hash da versão lida com fonte atual, publica sem sobrescrever edição concorrente (E0913). Não formatar recursivamente árvore por padrão.

Modelo incluído: apenas normaliza CRLF->LF, remove espaços ASCII finais em linhas sem comentários, coloca LF final se não vazio; preserva BOM/lexemas/comentários, compara tokens e layout, testa idempotência. Linhas com comentários conservam seus espaços finais. Não se trata de formatador CST completo, não reindenta nem prova IR semântica. Preservação de strings/escapes depende lexer atual, validada no conjunto de teste e não totalidade de UCD16.

#### S09.7.2 Integração VS Code

Projetar extensão local instalável via VSIX, sem dependência obrigatória do marketplace ou conta/internet. A extensão é opcional para o usuário; editor alternativo/terminal funciona. O uso de VS Code é integração com editor, não reprodução de sua interface.

Fase inicial: extensão .tata, identidade de linguagem tata, aliases Tatá, cores por gramática TextMate, configuração de comentários #, pares de delimitadores/aspas, 4 espaços, snippets PT-BR de mostrar, se, para, função, classe, tentar, detalhar, importar. Declarativo apenas, sem JS/execução, sem server. Esqueleto package.json versão 0.9.0, editor mínimo candidato ^1.85.0, publisher local de fixture. Não publicado como extensão oficial nem empacotado/instalado em .vsix. Realce por regex é aproximação de tokens; não substitui XID/NFC, parser, análise tipo/semântica. A configuração de indentação de editor é sugestão, não gramática. Teste auxiliar ECMAScript com as 47 palavras exatas e limites simples de substring valida compilação de regex nesse motor; não é prova de funcionamento Oniguruma, Oniguruma é o motor real associado ao realce TextMate no VS Code. Validar extensão em versões alvo efetivamente escolhidas/instaladas offline, inclusive Unicode, arquivos inválidos, snippets e tarefas.

Fase 1.0 proposta: tarefas explícitas de analisar, compilar, executar, inspecionar local, escolha de caminho de tata.exe previamente verificado e projeto explícito; não oferecer autorun ao abrir pasta, pacote ou fonte. Respeitar Workspace Trust, não executar tarefa/script formado por conteúdo de pacote, shell ou manifesto não confiável. Editor não baixa runtime/componente nem registra dados de usuário. Código de extensão mínimo; cliente local aponta para o driver, sem semantic engine paralelo. Se editor não tem servidor disponível, ainda oferecer realce/snippets e mensagem clara; não simular diagnósticos.

#### S09.7.3 Servidor de linguagem (LSP) local

Alvo de protocolo LSP 3.17, JSON-RPC 2.0 sobre stdin/stdout com Content-Length em bytes UTF-8. Sem TCP, websocket, HTTP, servidor remoto, projeto compartilhado ou pesquisa em rede. No protocolo, stderr só diagnóstico de ferramenta. Mensagens limitadas a 8 MiB, header até 1024 bytes, UTF-8 estrito, objetos JSON sem duplicatas de chave/escalares inválidos, profundidade <= 32; rejeitar frame inválido ou excedido com falha clara, ressincronizar apenas se comprovado limite; não interpretar lixo como comando. LSP/DAP têm schema de protocolo próprio, não manifesto de pacote; modelo testa framing de objeto único (não servidor/estado, lote ou stream concatenado), implementação trata frames incrementais, EOF, cancelamento e erros de parse/JSONRPC adequadamente. Cancelamentos e limites de fila impedem trabalho acumulado; orçamento do editor separado de benchmark de compilação.

Funcionalidade mínima alvo 1.0: initialize/shutdown/exit, sincronização de documento com versão e texto integral (mudanças incrementais só após testes), diagnóstico publishDiagnostics, completion, hover, definition, formatting; usar frontend único, símbolos importados, catálogo e ambientes reais do projeto. Hover mostra tipo inferido e assinaturas/falhas; completion filtra escopo/visibilidade, não importa automaticamente pacote. Definição aponta arquivo real permitido. Formatting usa formatador, retorna edições somente se snapshot corresponde. Inspeção de tipo/detalhamento adicional pode ser ação local futura, não motivo para duplicar engine. Não executar arbitrary workspace/executeCommand, code lens com efeito, links de rede ou tarefas ao analisar. Sem leitura fora das raízes permitidas, exceto kit oficial explícito e arquivos de projeto confiáveis selecionados; URIs file locais validadas/decode estrito e identidade física, ignorar esquemas remotos. Arquivo não salvo fica em overlay RAM por documento/version; nunca sobrescrever disco ou indexar conteúdo não confiável fora do projeto. Clear diagnostics/tag de versão no fechamento, resultados de análise antiga descartados. 

CLI posições em escalares base 1, LSP em linha base 0 e coluna em unidades UTF-16 (negociar utf-16 suportado; não interpretar colunas como bytes/visual ou UTF-8). Mapear offsets de byte da fonte UTF-8 exatamente, inclusive caractere fora BMP que ocupa duas unidades, CRLF e BOM presente na cópia efetivamente recebida; posições no meio de escalar/par substituto/CRLF inválidas, não arredondar silenciosamente. Mapear para posição de diagnóstico do CLI pela regra separada de lexer. UTF-16 do protocolo não altera representação de texto Tatá. Em alterações concorrentes validar versão/ranges. O teste de matriz verifica fronteiras válidas e inválidas deste conversor; não comprova integração VS Code/LSP.

#### S09.7.4 Depurador fonte a fonte — alvo proposto 1.1 (após núcleo)

Objetivo: pausa, breakpoint, próximo passo/entrar/sair, continuar, variáveis/frames tipados, stack trace e inspeção da IR. Separar de lançamento, não tornar obrigatório runtime pesado. Plano de uma única arquitetura, sem depender de servidor externo. O backend pode emitir pontos seguros e metadata com arquivo lógico/hash, linha/intervalo original, id de função/slot vivo, tipo e formato dos valores e decisões de detalhamento; arquivo separado .tata.map.json com versão, identidade do executável e snapshot. Não mostrar endereço bruto ou reinterpretar bytes arbitrariamente. Debug map não é fonte de confiança para liberar memória; validar versão/digest/localização e compatibilidade. A produção avaliará suporte de CodeView/PDB como formato interoperável futuro; não exige depurador comercial nesta etapa.

No perfil de desenvolvimento com depuração explícita, inserir instrumentação somente em estados consistentes, depois de inicialização/movimento/transferência completos, antes/depois de instruções por regra de mapeamento; mapear breakpoint não executável para posição realmente disponível ou marcar não verificado. Checkpoint registra stack/slots vivos de modo compatível com IR, limpeza e limites. Quando parado, ler valores por metadados tipados/cópias limitadas; não alterar propriedade, RC/COW, vida ou liberar local ainda usado. Valores otimizados/elididos são "indisponíveis", não fictícios. Implementação inicial pode preferir preservação de locals/provas necessárias e otimização compatível, nunca ignorar restrição estrita de detalhar, contexto de falha ou semântica. Depurar altera tamanho/tempo/recurso e não garante mesmo consumo de lançamento.

Adaptador `tata depurar --dap` segundo Debug Adapter Protocol sobre stdio, um processo filho próprio criado explicitamente, comunicação de controle em pipes anônimos locais privados, protocolo interno autenticado pelo nascimento e allowlist de handles herdados (STARTUPINFOEX/PROC_THREAD_ATTRIBUTE_HANDLE_LIST quando disponível, verificar flags/fechamento; não marcar todos os handles herdáveis). Não porta de rede, attach a terceiros, depuração remota, arbitrariedade de leitura de endereço, escrita de memória/expressão, função arbitrária de usuário na avaliação, "execute código" no console do depurador ou permissões elevadas. Lançar somente executável local verificado com metadata correspondente; encerrar próprio processo conforme solicitação e limpeza possível. LSP/arquivo não dispara depurador automaticamente.

Suporte DAP planejado: initialize, configuracao breakpoints/launch, configurationDone, threads (único fluxo inicial), stackTrace, scopes, variables paginadas e limitadas em profundidade/elementos, continue/next/stepIn/stepOut, pause em próximo checkpoint, terminate/disconnect, eventos stopped/terminated/output. Sem promessa de pause instantâneo durante I/O bloqueante ou estado nativo/externo. Breakpoints condicionais, watch evaluation arbitrária, memory editor, attach, time travel e concorrência não oferecidos inicialmente. Saída de programa é evento/canal distinto, não corrompe framing. Validar casos de falha recuperável/fatal, passo em finally, recursos e GC, origem de genéricos/OO e mapeamento da IR. Trata-se de projeto futuro, não código de depurador implementado.

---

### S09.8. Distribuição, orçamento e dependências

#### S09.8.1 Organização física planejada

~~~text
Tatá/
    bin/
        tata.exe
        [backend e vinculador fixados e necessários]
    runtime/
        [objetos/bibliotecas privadas nativas]
    biblioteca/
        [fontes, manifesto e catálogo oficiais]
    dados/
        unicode-16.0/
    docs/
        guia-iniciante/
        referencia/
        exemplos/
    licencas/
    manifesto-kit.json
~~~

A segunda raiz lógica contém o diretório biblioteca (estrutura física final pode usar raiz própria dentro do kit, sem alteração do namespace). Driver localiza recursos com base em instalação/manifesto confiáveis, não cwd/variáveis fornecidas por pacote/arquivo encontrado no PATH. Identidade de versão, SHA-256 de componentes, arquitetura, edição, hashes de fonte/biblioteca e arquivos privados, licenças, instruções de build e SBOM versionados. Validar a coerência do kit e do backend antes de compilar. Exigir verificação de origem e segurança da instalação; um manifesto autoeditável não é raiz criptográfica de confiança.

A distribuição essencial é proposta em ZIP portátil oficial para extração controlada e, após validação, instalador offline por usuário (sem privilégio admin obrigatório). A seleção de ferramenta de instalador e versões exatas de backend, runtime Win32 e redistribuíveis é tarefa de implementação, não escolher frameworks redundantes só por disponibilidade. Estudar LLVM opt/llc/lld-link ou integração equivalente do pipeline já previsto; fixar uma opção/versão suportada e distribuir só componentes necessários e redistribuíveis. Não instalar LLVM completo de desenvolvimento se bastarem as ferramentas selecionadas; não obrigar IDE, SDK/Visual Studio, Rust, Clang auxiliar, Python, Node, VM ou runtime .NET/Java no computador que usa a Tatá. A toolchain de **desenvolvimento do compilador** pode exigir Rust/LLVM e SDK específico; não confundir com dependências dos executáveis do usuário. Kits de desenvolvimento devem ser preparados com versões vendorizadas/auditadas para builds sem rede; não prometer que todas ferramentas podem ser redistribuídas antes da revisão jurídica.

Runtime privado nativo mínimo, APIs de SO autorizadas, sem introduzir framework HTTP, banco, GUI ou engine de jogos na base. Verificar no PE dependências DLL e arquitetura; binários não dependem da instalação de Python/Java/.NET nem de runtime do compilador em processo separado. Se CRT/import libs/componentes privados precisarem de redistribuição, definir licença, versão e entrega offline; não depender de download, instalação de VC Redistributable pela internet ou SDK oculto. DLLs de SO já suportado não contam como kit privado. Verificar execução em uma máquina limpa suportada sem ferramentas de desenvolvimento e com rede desativada. Extensão VS Code .vsix e depurador/bibliotecas grandes serão artefatos opcionais e compatíveis com o kit; não baixar de marketplace automaticamente. A manutenção offline deve permitir escolher arquivo de atualização local e verificar digest/compatibilidade antes de substituir; não implementar update que se execute sozinho.

Código aberto por requisito: licença MIT para código autoral segue **proposta**, sujeita à decisão/revisão original; LLVM, dados Unicode, libs e ferramentas têm seus próprios termos/avisos. Publicar fonte, instruções de build, versões, componentes e licenças após verificação. Não declarar lançamento, instalação, executáveis, tamanho ou desempenho já disponíveis.

#### S09.8.2 Dependências e metas mensuráveis preservadas

| Área | Meta inicial da Etapa 01 |
|---|---|
| MET-01 | Razão de tempo Tatá / melhor referência nativa equivalente: média geométrica <= 1,30; nenhuma > 1,75 |
| MET-02 | Razão pico de memória privada para cargas >=16 MiB: média geométrica <=1,50; nenhuma >2 |
| MET-03 | Exe mínimo de texto e componentes privados necessários <=2 MiB |
| MET-04 | Memória privada de execução mínima <=16 MiB |
| MET-05 | Partida+término mínimo P95 <=100 ms |
| MET-06 | Compilação completa representativa de 1.000 linhas, P95 <=3 s |
| MET-07 | Memória privada agregada da compilação <=512 MiB |
| MET-08 | Kit offline essencial instalado <=250 MiB |
| MET-09 | 100% da suíte obrigatória, nenhuma falha de memória conhecida |
| MET-10 | Todos testes obrigatórios offline de instalação, compilação, inspeção/execução |
| MET-11 | Equivalência de IR semântica e resultado/falhas dos pares simples/detalhado 100% |

Nenhuma meta mudou ou foi medida nesta etapa. Não transformar o tamanho do ZIP dos modelos Python no tamanho do compilador ou runtime. Usar protocolo de medição da Etapa 08: Windows 11 x64, hardware/SO/flags/documentação fixados, cargas iguais, dados brutos e comparações equivalentes nativas, sem B selecionado por conveniência. Testar impacto incremental de importar e não usar módulo, usar matemática ou textos, usar arquivos e tempo: tamanho PE, custo de inicialização, retenções/alocações necessárias, compilação e memória; separar custo de leitura de disco e ambiente. Medir gerenciador/formatador/servidor local com seus próprios workloads (cache frio/quente, árvore representativa, Unicode, pacotes) e limites; não misturar com MET-06/07 do workload definido. A versão 1.0 não será declarada conforme escondendo módulos desativados ou falso resultado de testes.

---

### S09.9. Ecossistema futuro: módulos separados

Conservar design de módulos/imports, tipos, status/falhas e única IR. Recursos futuros não são nova sintaxe obrigatória nem exportados na 1.0. Escolher dependências por função e reutilizar backend; qualquer recurso que exija novos handles duradouros, callbacks, concorrência, eventos ou FFI exige especificação e revisão de segurança antes de disponibilidade. Não usar `detalhar` como escape para liberar memória, acessar ponteiros ou tornar rede automática. A seguinte é proposta de ordem incremental, não cronograma ou release comprometida.

| Prioridade após 1.0 | Namespace de futuro | Objetivo / dependência candidata | Requisito antes de liberar |
|---|---|---|---|
| A | biblioteca.matemática_avançada | Trigonometria, exp/log, funções especiais, RNG explícito, matrizes; selecionar uma implementação numérica e contratos de erro | RNE/tolerância definida, domínio/falhas, reprodução/sorteio não confundidos com RNG interno |
| A | biblioteca.tempo_zonas | Timezones, offset, horário local e formato regional, dados locais versionados | Ambiguidade/inexistência de hora DST, edição de dados, regras de atualização offline e conversões precisas |
| A | biblioteca.bancos.sqlite | Banco SQLite embutido, arquivo local, preparar/parametrizar consultas, transações, valores e resultados tipados | Modelo de conexão/statement/rollback/close e ownership, cancelamento/limites e caminho físico, teste offline |
| B | biblioteca.redes.http | Cliente HTTP/HTTPS via WinHTTP no Windows, fallback plataforma futura quando especificada | Opt-in explícito, TLS/validação de certificados, limites de resposta, timeout, redirects/cancelamento |
| B | biblioteca.redes.tcp | Sockets TCP via Winsock, cliente e servidor locais/remotos conforme API futura | Propriedade de socket, framing, timeout, autenticação da aplicação, concorrência/limites |
| B | biblioteca.interface_gráfica | Janela, controles, eventos, layout e acessibilidade; janela Win32, fontes/texto por DirectWrite quando apropriado | Vida thread UI, ciclo de eventos/callbacks tipados, renderização/acessibilidade e empacotamento offline |
| B/C | biblioteca.gráficos | 2D comum a GUI e jogos; Direct2D/DirectWrite inicialmente, abstração de superfície/imagem | Tempos de vida de recursos/handles, validação de imagens, orçamento de recursos, recursos perdidos, contrato de layout |
| C | biblioteca.jogos | Loop, entrada, sprites, animação/tilemaps, colisão 2D e áudio reutilizando gráficos | Relógio/tempo de frame, recursos determinísticos quando aplicável, perf/VRAM, sem segunda engine base |
| C | biblioteca.áudio | Reprodução/controle e mixer, backend Windows selecionado, um codec/decoder por formato suportado | Limites de buffers, threads/latência, segurança de decoders, permissões de dispositivo |
| C+ | Extensão de gráficos/jogos 3D | Direct3D em backend separado, não misturar motores arbitrários | ABI/recursos GPU, erros, renderer/asset pipeline e testes; sem obrigar 3D em programa mínimo |

Banco: não construir SQL por concatenação de dados fornecidos por usuário; API planejada diferencia SQL estático/validado, parâmetros vinculados e resultados com valores ausentes/tipos definidos. SQLite é candidato de dependência local única, não embutir PostgreSQL/MySQL/ORM paralelos. Definir representação de NULL/outros tipos de armazenamento, transação com commit explícito e cancelamento/rollback em falhas (incluindo falhas do rollback relatadas segundo política), integração segura de paths, tamanho e validade UTF-8; não pressupor que liberar objeto automaticamente execute SQL arbitrário (Etapa 08). Sem servidor de banco externo obrigatório. Recursos long-lived não implementados na 1.0: pensar em handles vinculados ao bloco/protocolo de fechamento/vida auditados, não inventar destrutor do usuário ou RC para fechar transação sem contrato.

Rede: linguagem/kit/compilação continuam offline mesmo quando aplicativo usa módulo de rede explicitamente. WinHTTP/Winsock são candidatos nativos, não impor libcurl/framework async extra para o mesmo papel. TLS verificado pelo backend, sem modo inseguro padrão, sem desabilitar silenciosamente a validação de certificados, sem conexões durante importação ou atualização de pacote. Aplicação deve solicitar operação explicitamente, políticas de destino/timeout/limite, dados/erros/cancelamento definidos; assíncrono só depois da segurança de concorrência da Etapa 08. Servidores e bibliotecas avançadas exigem revisão própria.

GUI/jogos: manter serviço comum de janela/eventos/gráficos e texto (Win32, Direct2D e DirectWrite propostas), loop/entrada do jogo reúne componentes já disponíveis. Não duplicar renderizador e gerenciadores de janela para GUI e jogos nem depender de uma engine completa para imprimir texto. Inicialmente 2D nativa, integração DPI/Unicode/acessibilidade e offline; 3D, editor/recursos de jogo, formatos de mídia e áudio em etapas independentes. Modelos de vida de recurso (GPU/handle) e callbacks antes de API pública. Módulo futuro não amplia capacidades só via arquivo de pacote da 1.0. 

Complementos futuros: formatação numérica por locale/mais precisão, regex com limites e collation, estruturas/lazy iterators adicionais, streaming local e escrita atômica, testes de projeto, registry/assinaturas de pacote com pin e cache offline preservados. Não mudar semântica de núcleo por disponibilidade de bibliotecas de terceiro. Compatibilidade: manter versões exatas de kit/edição e contratos; qualquer novo módulo/dependência pede versão, inventário, revisão, workload e documentação de efeitos/falhas.

---


---

# Parte C — Gramática e catálogos finais

## Anexo A. EBNF normativa (TATA-GRAM-10)

~~~ebnf
(* TATA-GRAM-10 — Gramática sintática final da edição Tatá 1.0, v1.0.0, 10/12/2026.
   Produções e terminais idênticos a TATA-GRAM-08, apenas este comentário atualizado.
   Notação: = definição; , sequência; | alternativa; [ ] opção;
   { } repetição (zero ou mais); ( ) agrupamento; "..." terminal; ; fim.
   Maiúsculas sem aspas são terminais léxicos:
     IDENTIFICADOR, INTEIRO_LITERAL, DECIMAL_LITERAL, TEXTO_LITERAL,
     CARACTERE_LITERAL, NOVA_LINHA, INDENTA, DESINDENTA, FIM.
   Cada arquivo usa exatamente arquivo_entrada ou arquivo_modulo conforme driver.
   Léxico, condições contextuais e semântica: TATA-SPEC-1.0 (consolidações C01–C14).
   Sintaxe aceita não implica código semanticamente válido.
*)

arquivo_entrada = prefixo, { item_entrada }, FIM ;
arquivo_modulo = prefixo, { declaracao_topo }, FIM ;
prefixo = [ cabecalho_modulo ], { importacao } ;
cabecalho_modulo = "módulo", caminho, NOVA_LINHA ;
importacao = "importar", caminho, [ "como", IDENTIFICADOR ], NOVA_LINHA ;
caminho = IDENTIFICADOR, { ".", IDENTIFICADOR } ;

item_entrada = declaracao_topo | instrucao_sem_constante ;
declaracao_topo = [ visibilidade_topo ], nucleo_declaracao ;
visibilidade_topo = "público" | "privado" ;
nucleo_declaracao = declaracao_constante | funcao | classe | interface | registro ;
declaracao_constante = "constante", IDENTIFICADOR, [ ":", tipo ], "=", expressao, NOVA_LINHA ;

(* Tipos, declaração e uso de parâmetros genéricos: regras semânticas nas Etapas 03 e 05. *)
tipo = caminho, [ argumentos_tipo ] ;
argumentos_tipo = "[", lista_tipos, "]" ;
lista_tipos = tipo, [ ",", [ lista_tipos ] ] ;
parametros_genericos = "[", lista_parametros_genericos, "]" ;
lista_parametros_genericos = parametro_generico, [ ",", [ lista_parametros_genericos ] ] ;
parametro_generico = IDENTIFICADOR, [ ":", tipo ] ;
bases = tipo, { ",", tipo } ;

funcao = assinatura, ":", bloco ;
assinatura = "função", IDENTIFICADOR, [ parametros_genericos ], "(",
             [ lista_parametros ], ")", [ "->", tipo ] ;
lista_parametros = parametro, [ ",", [ lista_parametros ] ] ;
parametro = IDENTIFICADOR, ":", tipo ;

(* A gramática distingue corpos de tipos dos blocos de instruções. *)
classe = [ "abstrata" ], "classe", IDENTIFICADOR, [ parametros_genericos ],
         [ "herda", tipo ], [ "implementa", bases ], ":",
         NOVA_LINHA, INDENTA, membro_classe, { membro_classe }, DESINDENTA ;
membro_classe = "passar", NOVA_LINHA
              | [ visibilidade_membro ], ( campo_classe | construtor | metodo_classe ) ;
visibilidade_membro = "público" | "privado" | "protegido" ;
campo_classe = IDENTIFICADOR, ":", tipo, [ "=", expressao ], NOVA_LINHA
             | "constante", IDENTIFICADOR, ":", tipo, "=", expressao, NOVA_LINHA ;
construtor = "construtor", "(", [ lista_parametros ], ")", ":", bloco ;
metodo_classe = funcao
              | "virtual", funcao
              | "sobrescrever", funcao
              | "estática", funcao
              | "abstrata", assinatura, NOVA_LINHA ;
interface = "interface", IDENTIFICADOR, [ parametros_genericos ], [ "herda", bases ], ":",
            NOVA_LINHA, INDENTA, membro_interface, { membro_interface }, DESINDENTA ;
membro_interface = assinatura, NOVA_LINHA | "passar", NOVA_LINHA ;
registro = "registro", IDENTIFICADOR, [ parametros_genericos ], ":",
           NOVA_LINHA, INDENTA, membro_registro, { membro_registro }, DESINDENTA ;
membro_registro = IDENTIFICADOR, ":", tipo, [ "=", expressao ], NOVA_LINHA
                | "passar", NOVA_LINHA ;

(* Blocos exigem pelo menos uma instrução. Um bloco vazio usa passar. *)
bloco = NOVA_LINHA, INDENTA, instrucao, { instrucao }, DESINDENTA ;
instrucao = declaracao_constante | instrucao_sem_constante ;
instrucao_sem_constante = instrucao_simples | instrucao_composta ;
instrucao_simples = ( variavel_explicita | declaracao_tipificada | instrucao_posfixa
                      | "parar" | "continuar" | "passar" | retorno | lancamento ), NOVA_LINHA ;
variavel_explicita = "variável", IDENTIFICADOR, [ ":", tipo ], "=", expressao ;
declaracao_tipificada = IDENTIFICADOR, ":", tipo, "=", expressao ;
(* Se houver atribuição, o alvo é nome simples ou pós-fixo terminado em membro/índice.
   Sem atribuição, o pós-fixo deve terminar em chamada normal ou genérica. *)
instrucao_posfixa = posfixo, [ operador_atribuicao, expressao ] ;
operador_atribuicao = "=" | "+=" | "-=" | "*=" | "/=" | "%=" | "**="
                    | "&=" | "|=" | "^=" | "<<=" | ">>=" ;
retorno = "retornar", [ expressao ] ;
lancamento = "lançar", [ expressao ] ;

instrucao_composta = condicional | enquanto | para | repetir | escolha | detalhamento | protecao ;
(* Uma captura, finalmente opcional; ou somente finalmente. *)
protecao = "tentar", ":", bloco,
           ( captura, [ finalizacao ] | finalizacao ) ;
captura = "capturar", IDENTIFICADOR, ":", bloco ;
finalizacao = "finalmente", ":", bloco ;
condicional = "se", expressao, ":", bloco, [ "senão", alternativa_condicional ] ;
alternativa_condicional = condicional | ":", bloco ;
enquanto = "enquanto", expressao, ":", bloco ;
para = "para", IDENTIFICADOR, "em", expressao, ":", bloco ;
repetir = "repetir", ( expressao, "vezes", ":", bloco
                    | ":", bloco, "até", expressao, NOVA_LINHA ) ;
escolha = "escolher", expressao, ":", NOVA_LINHA, INDENTA,
          ramo_caso, { ramo_caso }, [ ramo_padrao ], DESINDENTA ;
ramo_caso = "caso", expressao, { ",", expressao }, ":", bloco ;
ramo_padrao = "padrão", ":", bloco ;
(* Catálogo estático de políticas definido em TATA-SPEC-07. *)
detalhamento = "detalhar", "(", lista_opcoes, ")", ":", bloco ;
lista_opcoes = opcao_detalhe, [ ",", [ lista_opcoes ] ] ;
opcao_detalhe = caminho, "=", expressao ;

(* Expressões, do menor para o maior nível de precedência.
   Repetições infixas binárias são associadas à esquerda.
   Potência associa à direita. Comparações encadeadas são inválidas. *)
expressao = disjuncao ;
disjuncao = conjuncao, { "ou", conjuncao } ;
conjuncao = negacao, { "e", negacao } ;
negacao = "não", negacao | comparacao ;
comparacao = bit_ou, [ operador_comparacao, bit_ou ] ;
operador_comparacao = "==" | "!=" | "<" | "<=" | ">" | ">=" ;
bit_ou = bit_xor, { "|", bit_xor } ;
bit_xor = bit_e, { "^", bit_e } ;
bit_e = deslocamento, { "&", deslocamento } ;
deslocamento = adicao, { ( "<<" | ">>" ), adicao } ;
adicao = multiplicacao, { ( "+" | "-" ), multiplicacao } ;
multiplicacao = unario, { ( "*" | "/" | "%" ), unario } ;
unario = ( "+" | "-" | "~" ), unario | potencia ;
potencia = posfixo, [ "**", unario ] ;
posfixo = primario, { sufixo } ;
sufixo = acesso_membro | acesso_indice | chamada | chamada_generica ;
acesso_membro = ".", IDENTIFICADOR ;
acesso_indice = "[", expressao, "]" ;
chamada = "(", [ lista_expressoes ], ")" ;
chamada_generica = "::", argumentos_tipo, chamada ;
lista_expressoes = expressao, [ ",", [ lista_expressoes ] ] ;

primario = IDENTIFICADOR | literal | "este" | "ancestral"
         | parentetizado | lista_literal | mapa_literal ;
literal = INTEIRO_LITERAL | DECIMAL_LITERAL | TEXTO_LITERAL | CARACTERE_LITERAL
        | "verdadeiro" | "falso" | "ausente" ;
(* (x) agrupa; (x,) e (x,y) são tuplas; () não é literal. *)
parentetizado = "(", expressao, [ ",", [ lista_expressoes ] ], ")" ;
lista_literal = "[", [ lista_expressoes ], "]" ;
mapa_literal = "{", [ lista_pares ], "}" ;
lista_pares = par_mapa, [ ",", [ lista_pares ] ] ;
par_mapa = expressao, ":", expressao ;
~~~

## Anexo B. Identificadores protegidos e opções

**Palavras reservadas (47):** `abstrata`, `ancestral`, `até`, `ausente`, `capturar`, `caso`, `classe`, `como`, `constante`, `construtor`, `continuar`, `detalhar`, `e`, `em`, `enquanto`, `escolher`, `este`, `estática`, `falso`, `finalmente`, `função`, `herda`, `implementa`, `importar`, `interface`, `lançar`, `módulo`, `não`, `ou`, `padrão`, `para`, `parar`, `passar`, `privado`, `protegido`, `público`, `registro`, `repetir`, `retornar`, `se`, `senão`, `sobrescrever`, `tentar`, `variável`, `verdadeiro`, `vezes`, `virtual`.

**Predefinidos (36):** `aproximar`, `booleano`, `caractere`, `decimal`, `decimal32`, `decimal64`, `dicionário`, `escrever`, `falha`, `inteiro`, `inteiro16`, `inteiro32`, `inteiro64`, `inteiro8`, `intervalo`, `ler`, `ler_opcional`, `lista`, `mostrar`, `natural`, `natural16`, `natural32`, `natural64`, `natural8`, `obter_valor`, `opcional`, `presente`, `tamanho`, `tamanho_bytes`, `tem_valor`, `tentar_converter`, `texto`, `truncar`, `tupla`, `valor_ou`, `vazio`.

| Chave | Valores canônicos |
|---|---|
| tipos.inteiro | automático, inteiro8, inteiro16, inteiro32, inteiro64, natural8, natural16, natural32, natural64 |
| tipos.decimal | automático, decimal32, decimal64 |
| tipos.inferência | automático, explícita |
| memória.armazenamento | automático, pilha, dinâmica |
| memória.alocação | automático, pilha, dinâmica |
| memória.transferência | automático, copiar, mover |
| erros.tratamento | automático, propagar, explícito |
| dados.representação | automático, canônica, compacta |
| otimização | automático, equilibrada, velocidade, tamanho, nenhuma |
| otimização.verificações | automático, manter, eliminar_com_prova |
| otimização.incorporação | automático, preferir, exigir, evitar |

## Anexo C. Diagnósticos e falhas

Forma pública TATA-... conforme C05. Origem e descrição completas no catálogo JSON. Histórico não emitível explicitado.

| Código | Categoria | Condição principal |
|---|---|---|
| TATA-A1001 | aviso | Aviso de confundibilidade Unicode de C03 |
| TATA-E0201 | diagnóstico de compilação/ferramenta | UTF-8/BOM/terminador inválido |
| TATA-E0202 | diagnóstico de compilação/ferramenta | Caractere de controle/invisível proibido |
| TATA-E0203 | diagnóstico de compilação/ferramenta | Identificador não NFC |
| TATA-E0204 | diagnóstico de compilação/ferramenta | Tabulação no código |
| TATA-E0205 | diagnóstico de compilação/ferramenta | Recuo inicial, salto ou desindentação inválidos |
| TATA-E0206 | diagnóstico de compilação/ferramenta | Delimitador incompatível/ausente |
| TATA-E0207 | diagnóstico de compilação/ferramenta | Literal numérico ou separador inválido |
| TATA-E0208 | diagnóstico de compilação/ferramenta | Texto/caractere/escape inválido |
| TATA-E0209 | diagnóstico de compilação/ferramenta | Operador/símbolo não suportado |
| TATA-E0210 | diagnóstico de compilação/ferramenta | Cabeçalho ou bloco inválido |
| TATA-E0211 | diagnóstico de compilação/ferramenta | Alternativa/reservada escrita incorretamente no contexto |
| TATA-E0212 | diagnóstico de compilação/ferramenta | Alvo ou instrução pós-fixa inválida |
| TATA-E0213 | diagnóstico de compilação/ferramenta | Atribuição em expressão ou comparação encadeada |
| TATA-E0214 | diagnóstico de compilação/ferramenta | Declaração/estrutura inválida nesse tipo de arquivo |
| TATA-E0215 | diagnóstico de compilação/ferramenta (histórico, não emitir) | Palavra reservada de extensão ainda sem produção |
| TATA-E0301 | diagnóstico de compilação/ferramenta | Tipo inválido/indefinido, aridade, uso de vazio em valor |
| TATA-E0302 | diagnóstico de compilação/ferramenta | Inferência insuficiente (ausente, lista/mapa vazio sem tipo) |
| TATA-E0303 | diagnóstico de compilação/ferramenta | Tipo ou par de conversões incompatível |
| TATA-E0304 | diagnóstico de compilação/ferramenta | Literal não representável no tipo exigido |
| TATA-E0305 | diagnóstico de compilação/ferramenta | Nome não inicializado, declaração repetida ou inválida |
| TATA-E0306 | diagnóstico de compilação/ferramenta | Constante/impossibilidade de avaliação constante ou mutação de constante |
| TATA-E0307 | diagnóstico de compilação/ferramenta | Operação incompatível ou tipo comum inexistente |
| TATA-E0308 | diagnóstico de compilação/ferramenta | Índice de tupla inválido ou não constante |
| TATA-E0309 | diagnóstico de compilação/ferramenta | Tipo de chave de dicionário não admitido |
| TATA-E0310 | diagnóstico de compilação/ferramenta | Registro/campo/padrão/construção/ciclo inline inválido |
| TATA-E0401 | diagnóstico de compilação/ferramenta | Condição ou operador lógico com tipo não booleano |
| TATA-E0402 | diagnóstico de compilação/ferramenta | Aridade de console não admitida ou tipo não formatável |
| TATA-E0403 | diagnóstico de compilação/ferramenta | Contagem de repetir não inteira ou valor não iterável por tipo |
| TATA-E0404 | diagnóstico de compilação/ferramenta | Tipo/quantidade de argumentos de intervalo inválidos |
| TATA-E0405 | diagnóstico de compilação/ferramenta | Seletor/rótulo inválido, rótulo não constante, duplicação ou avaliação constante falha |
| TATA-E0406 | diagnóstico de compilação/ferramenta | parar sem laço ou escolher envolvente válido |
| TATA-E0407 | diagnóstico de compilação/ferramenta | continuar sem laço envolvente válido |
| TATA-E0408 | diagnóstico de compilação/ferramenta | retornar fora de função |
| TATA-E0501 | diagnóstico de compilação/ferramenta | Declaração, assinatura, categoria de tipo, nome protegido ou alias duplicado/incompatível; visibilidade divergente de grupo |
| TATA-E0502 | diagnóstico de compilação/ferramenta | Forma de retornar incompatível com vazio ou resultado obrigatório |
| TATA-E0503 | diagnóstico de compilação/ferramenta | Caminho normal até o fim de função com resultado sem retornar valor |
| TATA-E0504 | diagnóstico de compilação/ferramenta | Nome qualificado/categoria de símbolo inacessível, privado, não chamável, não denotando valor |
| TATA-E0505 | diagnóstico de compilação/ferramenta | Nenhuma assinatura aplicável, inclusive construção genérica; detalhar motivos/argumentos |
| TATA-E0506 | diagnóstico de compilação/ferramenta | Parâmetros genéricos, aridade, inferência, limite ou instanciação de tipo inválidos (incluindo motivo de candidato) |
| TATA-E0507 | diagnóstico de compilação/ferramenta | Várias assinaturas não dominadas |
| TATA-E0508 | diagnóstico de compilação/ferramenta | Módulo/caminho, grafia, identidade física, prefixo ou contenção inválidos |
| TATA-E0509 | diagnóstico de compilação/ferramenta | Ciclo de importação ou tentativa de importar a entrada |
| TATA-E0510 | diagnóstico de compilação/ferramenta | Ciclo de dependências de constante/padrão |
| TATA-E0511 | diagnóstico de compilação/ferramenta | Tipo privado exposto por interface pública |
| TATA-E0512 | diagnóstico de compilação/ferramenta | Expansão polimórfica entre duas chaves da mesma declaração pelo caminho de dependências |
| TATA-E0601 | diagnóstico de compilação/ferramenta | Tipo nominal/categoria de base ou interface inválidos, identidade repetida ou ciclo de herança |
| TATA-E0602 | diagnóstico de compilação/ferramenta | Campo/constante/membro inválido, nome duplicado/ocultação por campo, inicializador proibido |
| TATA-E0603 | diagnóstico de compilação/ferramenta | Assinatura/grupo de membros ou construtores duplicado/incompatível, visibilidade/categoria divergente, ocultação |
| TATA-E0604 | diagnóstico de compilação/ferramenta | Receptor/seleção este/ancestral/categoria de membro inválidos |
| TATA-E0605 | diagnóstico de compilação/ferramenta | Membro ou construtor inacessível |
| TATA-E0606 | diagnóstico de compilação/ferramenta | Slot/sobrescrever inválido, virtual privado, chamada direta de ancestral abstrato |
| TATA-E0607 | diagnóstico de compilação/ferramenta | Classe abstrata/não construível ou slot abstrato sem implementação em classe concreta |
| TATA-E0608 | diagnóstico de compilação/ferramenta | Contrato/conformidade de interface incompatível, ausente ou conflitante |
| TATA-E0609 | diagnóstico de compilação/ferramenta | Forma/encadeamento de construtor inválidos (inclui ancestral implícito sem base acessível) |
| TATA-E0610 | diagnóstico de compilação/ferramenta | Leitura de campo não definido ou saída normal com campo não inicializado |
| TATA-E0611 | diagnóstico de compilação/ferramenta | Uso como valor, publicação ou despacho em receptor pendente de construção |
| TATA-E0612 | diagnóstico de compilação/ferramenta | Parâmetro/limite genérico de OO inválido, incluindo genéricos próprios em slots/requisitos dinâmicos |
| TATA-E0701 | diagnóstico de compilação/ferramenta | Chave fora do catálogo |
| TATA-E0702 | diagnóstico de compilação/ferramenta | Forma/valor de opção inválido |
| TATA-E0703 | diagnóstico de compilação/ferramenta | Chave repetida no mesmo cabeçalho |
| TATA-E0704 | diagnóstico de compilação/ferramenta | Mapa efetivo contraditório |
| TATA-E0705 | diagnóstico de compilação/ferramenta | Novo vínculo sem anotação sob inferência explícita |
| TATA-E0706 | diagnóstico de compilação/ferramenta | Armazenamento, alocação ou transferência exigida impossível/não demonstrada |
| TATA-E0707 | diagnóstico de compilação/ferramenta | Layout explícito incompatível/não demonstrado |
| TATA-E0708 | diagnóstico de compilação/ferramenta | Possível falha não reconhecida sob tratamento explícito |
| TATA-E0709 | diagnóstico de compilação/ferramenta | Transformação de otimização estrita não atendida |
| TATA-E0801 | diagnóstico de compilação/ferramenta | Layout/frame/ABI/limite interno estático não certificável, tipo/estrutura de suporte impossível |
| TATA-E0802 | diagnóstico de compilação/ferramenta | Forma/tipo de lançar inválido ou relançamento nu fora de captura |
| TATA-E0803 | diagnóstico de compilação/ferramenta | Construir tipo selado falha, reatribuir binder ou escrever membro somente leitura |
| TATA-E0804 | diagnóstico de compilação/ferramenta | retornar/parar/continuar saindo de finalmente |
| TATA-E0901 | diagnóstico de compilação/ferramenta | JSON, esquema, versão, ID, inventário/pin inválido |
| TATA-E0902 | diagnóstico de compilação/ferramenta | Contêiner, entrada, nome, caminho ou encoding de pacote inválido |
| TATA-E0903 | diagnóstico de compilação/ferramenta | Limite de contêiner/inventário excedido |
| TATA-E0904 | diagnóstico de compilação/ferramenta | Hash, tamanho ou integridade de conteúdo/cache divergente |
| TATA-E0905 | diagnóstico de compilação/ferramenta | Pacote requerido não localizado localmente; nenhuma tentativa de rede |
| TATA-E0906 | diagnóstico de compilação/ferramenta | Conflito de seleção, identidade, ciclo ou limites do grafo |
| TATA-E0907 | diagnóstico de compilação/ferramenta | Trava ausente, malformada/divergente ou par manifesto/trava incompleto |
| TATA-E0908 | diagnóstico de compilação/ferramenta | Overlay, prefixo de módulo, autoridade de dependência ou entrada inválida |
| TATA-E0909 | diagnóstico de compilação/ferramenta | Fonte não pode ser analisada/formatada com contrato exigido |
| TATA-E0910 | diagnóstico de compilação/ferramenta | Posição/framing/protocolo de ferramenta inválido |
| TATA-E0911 | diagnóstico de compilação/ferramenta | Invocação CLI inválida |
| TATA-E0912 | diagnóstico de compilação/ferramenta | Ambiente/kit/backend ou operação local necessária indisponível |
| TATA-E0913 | diagnóstico de compilação/ferramenta | Destino, conflito de gravação ou publicação segura impossível |
| TATA-E1001 | diagnóstico de compilação/ferramenta | Orçamento documentado de análise/avaliação/especialização excedido (C11) |
| TATA-F0301 | recuperável | Overflow inteiro ou resultado real arredondado não finito |
| TATA-F0302 | recuperável | Divisão/resto por zero |
| TATA-F0303 | recuperável | Falha de conversão explícita de valor/dado/faixa/precisão |
| TATA-F0304 | recuperável | Domínio inválido de expoente ou deslocamento |
| TATA-F0305 | recuperável | Índice dinâmico fora dos limites |
| TATA-F0306 | recuperável | Obtenção de payload ausente |
| TATA-F0307 | recuperável | Chave inexistente em leitura exigida |
| TATA-F0308 | recuperável | Chave duplicada ao construir mapa |
| TATA-F0401 | recuperável | EOF em ler exigida, sem linha pendente |
| TATA-F0402 | recuperável | Erro de transporte de entrada |
| TATA-F0403 | recuperável | Codificação da linha inválida/truncada |
| TATA-F0404 | recuperável | Erro de escrita ou flush |
| TATA-F0405 | recuperável | Contagem de repetir negativa quando avaliada |
| TATA-F0406 | recuperável | Passo zero de intervalo quando avaliado |
| TATA-F0407 | recuperável | Mutação conflitante de lugar reservado |
| TATA-F0801 | fatal controlada | Recurso de heap recusado após estratégia de retry definida |
| TATA-F0802 | fatal controlada | Orçamento de frame/pilha excedido antes de ingresso |
| TATA-F0803 | fatal controlada | Limite representacional de recurso, capacidade/offset/contador |
| TATA-F0804 | recuperável | lançar texto |
| TATA-F0806 | recuperável | Falha obtendo seed do hash do SO |
| TATA-F0901 | recuperável | Argumento fora do domínio desta operação. |
| TATA-F0902 | recuperável | Dados não representam texto Unicode válido. |
| TATA-F0903 | recuperável | Caminho ou tipo especial não permitido. |
| TATA-F0904 | recuperável | Não foi possível realizar a operação local. |
| TATA-F0905 | recuperável | Limite explícito de leitura excedido. |
| TATA-F0906 | recuperável | Relógio local indisponível ou fora do domínio. |
| TATA-I0801 | invariante | Violação detectada de invariante interna (não falha de usuário) |

## Anexo D. Biblioteca essencial

| Módulo | Assinaturas | Tipos públicos | Constantes |
|---|---:|---:|---:|
| biblioteca.matemática | 48 | 0 | 2 |
| biblioteca.textos | 14 | 0 | 0 |
| biblioteca.coleções | 18 | 0 | 0 |
| biblioteca.caminhos | 8 | 0 | 0 |
| biblioteca.arquivos | 11 | 0 | 0 |
| biblioteca.pastas | 5 | 1 | 0 |
| biblioteca.tempo | 16 | 4 | 0 |

Só esses módulos são importáveis da biblioteca oficial na 1.0; as chamadas de núcleo são predefinidas. O JSON de API fixa assinaturas e falhas; S09 detalha os contratos.

# Parte D — Exemplos oficiais e aceitação

## Casos de leitura

Os 68 casos do manifesto CF são expectativas para implementação. Os seguintes são exemplos selecionados (stdout esperado, não execução Tatá); o pacote inclui todos, negativos e pares de inspeção. Cada exemplo é programa separado. Não concatenar fontes de casos diferentes.

### CF001 — Primeiro programa

Arquivo principal.tata:

~~~tata
mostrar("Olá, mundo!")
~~~

Saída prevista (LF):

~~~text
Olá, mundo!
~~~

### CF003 — Soma até zero

Arquivo principal.tata:

~~~tata
soma = 0
enquanto verdadeiro:
    número = inteiro(ler())
    se número == 0:
        parar
    soma += número
mostrar(soma)
~~~

Entrada prevista em UTF-8 (hex): 330a2d320a350a300a

Saída prevista (LF):

~~~text
6
~~~

### CF008 — Texto escalar e NFC explícita

Arquivo principal.tata:

~~~tata
importar biblioteca.textos como tx
s = "e\u{301}"
mostrar(tamanho(s), tamanho_bytes(s), s == "é")
mostrar(tx.normalizar_nfc(s) == "é")
~~~

Saída prevista (LF):

~~~text
2 3 falso
verdadeiro
~~~

### CF010 — Valor COW e snapshot de iteração

Arquivo principal.tata:

~~~tata
a = [1, 2]
b = a
b[0] = 9
para item em a:
    a.adicionar(item)
mostrar(a, b)
~~~

Saída prevista (LF):

~~~text
[1, 2, 1, 2] [9, 2]
~~~

### CF012 — Registro genérico e formato nominal simples

Arquivo principal.tata:

~~~tata
registro Caixa[T]:
    conteúdo: T
b = Caixa(42)
mostrar(b)
~~~

Saída prevista (LF):

~~~text
Caixa(conteúdo: 42)
~~~

### CF013 — Módulo com segmento protegido e alias explícito

Arquivo principal.tata:

~~~tata
importar util.texto como tx
mostrar(tx.dobro(5))
~~~

Arquivo util/texto.tata:

~~~tata
módulo util.texto

público função dobro(n: inteiro) -> inteiro:
    retornar n * 2
~~~

Saída prevista (LF):

~~~text
10
~~~

### CF015 — Interface, virtual e sobrescrita

Arquivo principal.tata:

~~~tata
interface Descritível:
    função descrever() -> texto
classe Base implementa Descritível:
    público virtual função descrever() -> texto:
        retornar "base"
classe Derivada herda Base:
    público sobrescrever função descrever() -> texto:
        retornar "derivada"
a: Descritível = Derivada()
mostrar(a.descrever())
~~~

Saída prevista (LF):

~~~text
derivada
~~~

### CF017 — Inicializador puro de coleção por instância

Arquivo principal.tata:

~~~tata
classe Grupo:
    público itens: lista[inteiro] = []
a = Grupo()
b = Grupo()
a.itens.adicionar(1)
mostrar(a.itens, b.itens)
~~~

Saída prevista (LF):

~~~text
[1] []
~~~

### CF019 — Falha de biblioteca reconhecida sob explícito

Arquivo principal.tata:

~~~tata
importar biblioteca.matemática como mat
detalhar(erros.tratamento = explícito):
    tentar:
        mostrar(mat.raiz_quadrada(-1.0))
    capturar erro:
        detalhar(erros.tratamento = propagar):
            mostrar(erro.código)
~~~

Saída prevista (LF):

~~~text
TATA-F0901
~~~

### CF020 — Falha primária e secundária

Arquivo principal.tata:

~~~tata
tentar:
    tentar:
        lançar "primária"
    finalmente:
        lançar "secundária"
capturar erro:
    mostrar(erro.mensagem, erro.suprimidas, erro.primeira_secundária)
~~~

Saída prevista (LF):

~~~text
primária 1 presente("TATA-F0804")
~~~

### CF024 — Registro recursivo por lista e cópia de valor

Arquivo principal.tata:

~~~tata
registro Nó:
    valor: inteiro
    filhos: lista[Nó]
a = Nó(1, [])
b = a
a.filhos.adicionar(b)
mostrar(b, a)
~~~

Saída prevista (LF):

~~~text
Nó(valor: 1, filhos: []) Nó(valor: 1, filhos: [Nó(valor: 1, filhos: [])])
~~~

### CF025 — Calendário UTC

Arquivo principal.tata:

~~~tata
importar biblioteca.tempo como t
d = t.data(2024, 2, 28)
mostrar(t.formatar_data(t.adicionar_dias(d, 1)))
i = t.de_utc(t.data(1970, 1, 1), t.horário(0, 0, 0))
mostrar(t.formatar_utc(i))
~~~

Saída prevista (LF):

~~~text
2024-02-29
1970-01-01T00:00:00.000000000Z
~~~

### CF026 — Criar exclusivo sem sobrescrever

Arquivo principal.tata:

~~~tata
importar biblioteca.arquivos como arq
arq.criar_texto("resultado.txt", "Tatá!")
tentar:
    arq.criar_texto("resultado.txt", "alterado")
capturar erro:
    mostrar(erro.código)
mostrar(arq.ler_texto("resultado.txt"))
~~~

Saída prevista (LF):

~~~text
TATA-F0904
Tatá!
~~~

## Matriz de aceitação da Tatá 1.0 (TATA-ACE-10)

Versão 1.0.0 — 10/12/2026 — critérios de implementação, não certificado de produto. Os 15 REQ e 11 MET de S01, as exigências das S02–S08 e ACE09-01–16 continuam. Cada gate abaixo agrega provas; um teste unitário não substitui o gate. Todos os gates G01–G12 são pendentes na implementação de produção; evidências documentais e modelos executados são parciais. ACE09-15/16 exigem evidência somente antes de publicar os recursos futuros correspondentes.

| Gate | Área e referências | Requisito de aprovação (produção) |
|---|---|---|
| G01 | Arquitetura e escopo; DEC-01–14, REQ-01–15 | Uma linguagem, um frontend/IR/backend AOT x64, fonte de topo sem main obrigatório; sem modo inseguro; escopo/versionamento, documentação e contratos rastreáveis. Build real com componentes fixados, não substituir semântica por LLVM. |
| G02 | Léxico, gramática e Unicode; DEC-15–30; ACE09-02,05 | Verificar LR(1) e parser real nos dois símbolos iniciais; todos vetores/arquivos; UCD16 oficial integral (NFC/XID/ignorado/bidi/casefold/case/White_Space/UTS39), escapes, offsets/UTF16, fuzz e rejeição determinística, sem crash. |
| G03 | Tipos, operações e constantes; DEC-31–50 | Matrizes de faixa/conversão, RNE/subnormais/zeros, bits e texto, limites de divisão/resto/deslocamento, tipos comuns, compostos, opcionais, predicados e defaults; constantes DAG, rejeições em trecho inalcançável e mesmos efeitos nos perfis. |
| G04 | I/O e fluxo; DEC-51–70; ACE09-09/14 | Console Win32 largo e redirecionado, EOF, UTF-8/UTF-16, prompts, escrita parcial, flush; curto-circuito, repetir/intervalo/controle, avaliação única, reservas, efeitos e limpeza; comparar bytes/status/efeitos em testes reais. |
| G05 | Funções e módulos; DEC-71–94; ACE09-02 | Resolução, retorno/CFG, sobrecargas/ranking, genéricos/inferência, ciclo/expansão, exposição privada, identidades físicas e cadeia de imports, DAG de padrão/constantes; sem execução de import. |
| G06 | OO e valor/referência; DEC-95–124 | Herança simples, slots/dispatch/interfaces, composição, encapsulamento, construtores/cadeia, CFG must, proibir escape de pendente, subtipagem e tipos invariantes; testar identidade e layout base no alvo. |
| G07 | Detalhar, inspeção e equivalência; DEC-125–150; MET-11; ACE09-13 | 11 chaves e conflitos, resets/escopo, origem de definição/site, guardas/provas, falhas e layouts; comparar estrutura IR integral e saídas/falhas dos pares equivalentes, rejeitar exigência impossível, distingir tipo diferente. 100% dos pares equivalentes obrigatórios, não só hash. |
| G08 | Memória/ABI/segurança; DEC-151–178; ACE09-03,04,06 | Todos slots/mascaras e caminhos, COW profundo/reserva/snapshots, RC/coleta/ciclos/pendentes, OOM/pilha/overflow/F/X por injeção, sem uso de usuário em X, prova de frame e unwind real, memória e ABI Windows x64, IR pós-passes sem UB/poison indevido. Sanitizers e leak-check em ambientes apropriados, também testes nativos e instrumentação de alocador; fuzz/property/diferencial. Sem falha de memória conhecida nos recursos suportados (MET-09); cobertura documentada de caminhos. Testes finitos não são prova universal. |
| G09 | Biblioteca e pacotes; DEC-181–198; ACE09-01–08,14 | 120 assinaturas/7 módulos, efeitos e tipos; operações Win32 verificadas por handle, falhar fechado em alias/reparse/TOCTOU, relógio real, UTF8; ZIP headers/limites/path e digest real, travas tipadas, cache/staging/crash recovery, ausência de execução/rede. |
| G10 | Ferramentas e integração; DEC-199–203,208–221; ACE09-09–11 | CLI status/diagnósticos, origem e stdout/stderr, alvo, perfis, publicação de saída segura, formatador lossless/idempotente/paridade IR, editor opcional testado se oferecido (LSP/VSIX), inspeção; executar os 68 casos CF nos dois perfis (136 invocações de compilação previstas, 78 execuções + 6 comparações de pares previstas), estender cobertura à suíte histórica inteira, rejeições negativas verificam códigos e ausência de exe. |
| G11 | Distribuição e offline; DEC-07,10,12,183,204; ACE09-12; MET-08/10 | Kit portátil/instalador escolhido conforme 09, edição Windows 11 x64 limpa, binários PE/ABI e DLLs auditados, licenças/SBOM/hashes, sem internet nem IDE/VM/compilador para exe; instalação e operações offline com rede bloqueada, logs reais. Licença própria MIT proposta, confirmar; verificar termos de LLVM/Unicode/CRT e outros. |
| G12 | Desempenho/conformidade; DEC-11,179–180,206; MET-01–11 | Todos ensaios B01–B10 e critérios da Etapa 08, referência C e C++ equivalentes, logs brutos/flags/hardware/SO, agenda e estatísticas; nenhuma meta omitida. Publicar desvios para revisão; correção, memória segura, offline e equivalência são bloqueadores, não compensáveis por velocidade. |

### Aplicação

- G01–G12 são escopo da 1.0. ACE09-15 (depurador) e ACE09-16 (módulos futuros) são gates de recurso posterior. VS Code opcional para o usuário; se distribuído, o componente precisa dos testes correspondentes.
- Suite oficial CF: cada caso usa fonte avulsa com raiz de fontes própria e entrada principal.tata. Compilar separadamente por perfil em diretório local temporário fresco, sem rede, sem executar automaticamente durante análise. Rejeição exige status 1, pelo menos um dos códigos relevantes do manifesto, nenhum exe de saída. Compilação positiva status 0, diagnóstico JSON válido (sem erro), exe PE32+ x64. Executar exe explicitamente em diretório local da fixture, com stdin binário, capturar stdout/stderr binários; comparar status, bytes de stdout, prefixo de falha se aplicável, bytes de arquivos esperados; não aceitar crash/status externo como falha definida. Validar hashes e identidade antes do uso. O runner nunca substitui sandbox de testes/Job Object ou teste de acesso físico Win32.
- Pares EQ: validar relatório de cada membro com --fase semantica e --formato json, mesma versão/alvo/perfil e identidade de entrada, digest recomputado e comparação de bytes JSON canônicos; EQ03 deve diferir por tipo. Não comparar saída isoladamente. Executar ambos perfis, em ambiente equivalente.
- Todos os logs da produção devem registrar versão/hashes de compilador/runtime/kit, plataforma, arquitetura, perfil, fonte/caso, tempo/limites do harness, comandos, códigos, bytes/arquivos esperados e observados, falha/skip explícito. Teste ausente, não executado ou timeout não conta como aprovação. Falha inesperada bloqueia o gate. Testes de falhas fatais/injeção e ambiente Windows não devem enfraquecer runtime para passar.
- Usar os modelos antigos como oráculos de valores/descritores, não chamar Python no executável final. Incluir verificações independentes de operações e equivalência, mutações e fault injection, Unicode16 e C/C++ baselines completas. O manifesto CF complementa, não reduz a matriz anterior e não substitui as suítes nativas necessárias.
- O documento de rastreabilidade contém os 207 ADR anteriores, 14 consolidações, riscos, requisitos, metas e ACE09 com origem. A implantação dos testes deve relacionar cada novo caso ao DEC/REQ/Gate em issue/commit. Nenhum gate de produção foi aprovado nesta etapa.

### Evidências obtidas na Etapa 10

- Integridade de 20 artefatos-base e inventários dos oito kits anteriores.
- 17 regressões reproduzidas, comparadas a logs antigos; ver registros do pacote.
- Gramática formal final equivalente à da 08: 85 produções, 300 BNF, 2.093/2.009 estados LR(1), zero conflitos.
- 136/136 vetores 02, 315/315 fontes anteriores, 118/118 trechos marcados na documentação antiga, 10/10 fontes de benchmark reconhecidas.
- 68 novos casos, 71/71 arquivos com sintaxe esperada (66 aceitos, 5 rejeitados). 39 execuções esperadas, 29 compilações a rejeitar, 3 pares de inspeção por perfil; **nenhum executado por compilador Tatá**.
- 67/67 testes dirigidos de integração de modelos/contratos, incluindo F09 nos canais de 08; 120/120 assinaturas com conjuntos de falha compatíveis.
- Dados Unicode do adaptador local 15.0.0, não validação completa da UCD16.0.0. Nenhuma medição Tatá/validação Win32 nesta etapa.

# Parte E — Próxima iniciativa: implementação do compilador

## Plano de implementação do compilador Tatá — proposta 1.0.0

Este plano prepara o projeto seguinte, não inicia sua execução. Avançar por autorização explícita do responsável. A edição 1.0 da linguagem foi especificada; a versão do compilador evolui separadamente (protótipos 0.x). A arquitetura é a aprovada em DEC-05–07.

### 1 — Infraestrutura e frontend sintático (bootstrap)

- Criar workspace Rust com driver tata, módulos internos para fontes/origem, Unicode, lexer, parser/AST/CST, diagnósticos; considerar separar crates só quando facilitar testes/fronteiras reais. Não impor dois frontends ou parser de editor paralelo. Fixar toolchain, versão LLVM/LLD e componentes Win32 redistribuíveis após avaliar compatibilidade e licenças. Sem dependência redundante.
- Trancar dependências, preparar cache/vendor local e manifesto de kit/SBOM; registrar origem e licenças. Não usar a versão Unicode do host: obter offline e verificar os dados oficiais da edição 16.0.0, gerar tabelas e testes com dados de conformidade.
- Tokenizador UTF-8 estrito, layout, spans, AST com papéis de entrada/módulo; validação LSP posicional por adaptador; parser conforme TATA-GRAM-10, recuperação de erro apenas para diagnóstico sem marcar fonte inválida válida.
- CLI inicial tata analisar, texto/JSON versão 1, sem execução; todos os casos sintáticos originais e novos, UCD16, fuzz/limites e posições. **Saída de fase:** frontend testado, não compilador de produção. Gates G01/G02 parciais e regressões.

### 2 — Semântica estática e Tatá IR

- Implementar módulos/identidade/visibilidade e catálogo predefinido primeiro, depois tabela de tipos/aliases, literais/conversões exatas, constantes/DAG, escopos e lugares; funções, ranking/sobrecargas, retorno/CFG, genéricos, registros, OO (classe/interface/slots, embargo e inicialização) e opções de detalhar.
- Resolver cada caso com mesmo pipeline: AST -> elaboração tipada -> Tatá IR com controle, slots/máscaras, operações de lugar/reserva, adaptadores canônicos, efeitos/recuperáveis/fatais e canais. Registrar decisões, tipos concretos, origens/ordem estável de nós. Elaboração/otimização não depende de modo iniciante.
- Verificar IR (dominância, tipos, inicialização, ownership, escape, destinos/efeitos, escopo/cleanup, coerência de tabelas/metadata); estado/prova e rejeição transparente. Inspecionar --fase semantica, relatório/projeção C09, comparação dos pares; backend ainda não precisa existir para semântica.
- Usar oráculos/matrizes existentes, casos CF, testes específicos de negativa; finalizar cobertura íntegra, nenhuma aceitação silenciosa de recurso não implementado. Gates G03–G07 parciais.

### 3 — Backend nativo e runtime seguro

- Primeiro recorte de programa mínimo usando o mesmo IR: baixar para LLVM IR, COFF windows-x64 e lld, PE32+, stdout UTF-8 redirecionado/console. Não distribuir protótipo como 1.0.
- Implementar checagens aritmética/índice/domínio/float RNE, heap/headers/descritores, RC forte, COW e snapshot de valores, reserva estável, ciclos seletivos, publicação de pendentes, slots/cleanup iterativo, F/X e pacote 32B, ABI x64 de status e slots.
- Suporte chamadas/instâncias, objetos/dispatch e layout canônico/compacto elegível. Cotas/frame e evidência após LLVM/LLD, guardas/flags e verificador de passes; não confiar em catch de AV/stack overflow. Sem panics cruzando ABI, não usar fallback que contradiga políticas estritas. Capturar saída explícita e validar PE/dependências.
- Testes em Windows 11 x64 real/VM limpa, instrumentação/fault injection, ASan/UBSan ou equivalentes nos componentes suportados, leak-check real, fuzzer; registrar falhas de ambiente em vez de "aprovar". Completar gates G03–G08 progressivamente nos recursos implementados. Nada de FFI pública, VM ou ponteiros expostos.

### 4 — Biblioteca, pacotes e ecossistema essencial

- Implementar as 120 assinaturas em 7 módulos, com catálogo e facades confiáveis; preservar console predefinido. Matemática, textos, coleções, caminhos, arquivos/pastas, tempo; adaptadores Win32 por handle, Unicode e clocks testados, reparse/TOCTOU falham fechado.
- Manifesto/trava .tatapacote fonte, grafo/pins/digest/cache, staging e recovery, testes de ZIP adversarial e segurança de import/paths sem rede/scripts. Duas raízes apenas.
- CLI completa, inspetor/plano/otimizada com evidências, formatter lossless, documentação PT-BR, VSIX/LSP opcional após teste, kit offline portátil/instalador. Sem baixar componentes no uso. Depurador 1.1, GUI/visual declarativa/jogos/banco/rede/áudio são plano posterior e não alteram escopo da 1.0.
- Saída: gates G09/G10/G11 reais; testar clean install, licenças e inventário, não apenas código de referência. 

### 5 — Auditoria, conformidade, desempenho e lançamento

- Rodar todos os tests CF, suítes históricas estendidas a compilador real, UCD16, pares de detalhar, inferência/IR e comparação de perfis. Testes de falha nativa/ABI/memória, I/O, Win32 e pacote offline. Resolver erros antes de marcar gate. Testar regressões por versão.
- Medir B01–B10, referências equivalentes C/C++, método e metas MET-01–11; produzir dados brutos e avaliador, publicar resultados e investigar desvios. Segurança/offline/equivalência obrigatórios. Nenhuma alteração de meta ou ocultação de teste.
- Auditar licenças/versions/hash/manifestos, instruções build offline e instalador, documentação usuário e referência. Confirmar licença aberta própria, registrar riscos residuais e critérios aprovados. Somente marcar implementação 1.0 quando evidência de todos gates e release autorizados.

### Sugestão inicial de organização do repositório

    tata/
      Cargo.toml
      Cargo.lock
      compilador/       # Rust: frontend + semântica + IR + driver + backend
      runtime/          # fronteira nativa mínima e ABI interna
      biblioteca/       # fontes oficiais e catálogo autenticado
      unicode/          # dados fixados e geradores auditados
      especificacao/    # documento final, gramática, ADR
      testes/           # oráculos, CF, fuzz, alvos Windows, benchmarks
      ferramentas/     # pacotes, formatter/inspeção (reusam frontend)
      extensao-vscode/  # opcional, sem engine semântica duplicada
      distribuicao/    # kit, SBOM/licenças, instalação offline
      docs/             # guia e referência PT-BR

Estrutura proposta, não arquivos criados nesta etapa; evitar arquitetura por microserviços ou dependência de linguagem dinâmica no produto. Manter a suíte de validação com Python stdlib apenas como ferramenta de desenvolvimento/teste. Passos de implementação são futuros; não avançar sem autorização do responsável.


## Registro de decisões (índice completo)

A decisão histórica é preservada pela linha/arquivo de origem; as consolidações são parte A. O estado de conformidade é separado. Consultar rastreabilidade_v1.0.0.json para 107 riscos, requisitos e referências completas.

| DEC | Decisão | Gate |
|---|---|---|
| DEC-01 | Nome Tatá, extensão `.tata`, ferramentas `tata`, PT-BR e UTF-8 | G01 |
| DEC-02 | Tipagem estática com inferência segura | G01 |
| DEC-03 | Entrada de topo em uma unidade executável; classes opcionais | G01 |
| DEC-04 | Multi-paradigma com OOP nativa, herança simples e interfaces | G01 |
| DEC-05 | Compilador em Rust | G01 |
| DEC-06 | Tatá IR própria + LLVM/LLD, um backend AOT | G01 |
| DEC-07 | PE32+/ABI Windows x64, kit e execução offline | G01 |
| DEC-08 | Memória segura por padrão, propriedade e referências controladas | G01 |
| DEC-09 | `detalhar` normaliza para a mesma IR semântica, sem reduzir segurança; inspeção integrada | G01 |
| DEC-10 | Runtime/biblioteca modulares; sem redes ou dependências redundantes obrigatórias | G01 |
| DEC-11 | Metas comparativas com C e C++ e protocolo reproduzível | G01 |
| DEC-12 | Licença MIT proposta para código próprio; auditoria de redistribuição | G01 |
| DEC-13 | Escopo 1.0 e protótipos 0.x separados da versão do documento | G01 |
| DEC-14 | Diagnósticos PT-BR com posição, motivo e sugestão segura | G01 |
| DEC-15 | UTF-8 estrito; LF/CRLF; BOM inicial único; posições originais | G02 |
| DEC-16 | Identificadores em NFC, perfil XID, UCD 16.0.0 fixada; identidade sensível a caixa/acentos | G02 |
| DEC-17 | Controles brutos proibidos, exclusão de ignoráveis dos identificadores, aviso de confundibilidade | G02 |
| DEC-18 | 43 palavras ativas e quatro reservas de extensão; grafia canônica PT-BR | G02 |
| DEC-19 | Blocos por dois-pontos e indentação exata de quatro espaços; `passar` para bloco vazio | G02 |
| DEC-20 | Comentários de linha #; NOVA_LINHA; continuação somente por delimitadores | G02 |
| DEC-21 | Literais com ponto decimal, bases explícitas, separador _, aspas dupla/simples e escapes | G02 |
| DEC-22 | Precedência explicitada; lógica e/ou/não; atribuição não expressiva; comparação sem cadeia | G02 |
| DEC-23 | Atribuição simples, declaração tipificada/variável/constante com inicialização e alvos restritos | G02 |
| DEC-24 | Símbolos iniciais distintos para entrada/módulo; cabeçalho opcional e imports no prefixo | G02 |
| DEC-25 | Formas de controle se/senão se, enquanto, para, repetir, escolha e saídas | G02 |
| DEC-26 | Funções tipadas nos parâmetros; retorno opcional; genéricos por colchetes e chamada explícita ::[T]() | G02 |
| DEC-27 | Casca OOP e registro; uma classe base e várias interfaces; corpos de tipo distintos | G02 |
| DEC-28 | Casca de detalhar por opções chave=expressão e bloco comum; políticas da Etapa 07 | G02 |
| DEC-29 | mostrar/ler e nomes de tipos são predefinidos, não palavras-chave; chamadas comuns | G02 |
| DEC-30 | EBNF e condições contextuais versionadas; verificação reproduzível independente do compilador | G02 |
| DEC-31 | Tipos estáticos fixos, aliases canônicos, parametrizações invariantes, identidade nominal | G03 |
| DEC-32 | Inteiros/naturais 8,16,32,64 bits; complemento de dois e faixa verificada | G03 |
| DEC-33 | Decimais binary32/64 finitos, RNE, subnormal, zero com sinal; decimal64 padrão | G03 |
| DEC-34 | Booleano 1 byte; caractere escalar 4 bytes; sem coerção numérica/lógica | G03 |
| DEC-35 | Texto UTF-8 imutável, sem NFC de conteúdo, unidade escalar/bytes explícita | G03 |
| DEC-36 | Vazio é ausência de resultado, não valor armazenável | G03 |
| DEC-37 | Contextualização de literal, padrão inteiro32 e literal grande inteiro64, decimal64 padrão | G03 |
| DEC-38 | União por domínio; contexto de operando tipado; destino não retroage; comparação inteira exata | G03 |
| DEC-39 | Vínculo inicializado e mutável com tipo fixo; formas deliberadas de declaração | G03 |
| DEC-40 | Constante exige avaliação pura na compilação e tipos constantes recursivos; sem efeitos de importação | G03 |
| DEC-41 | Implícitas por identidade, domínio exato e uma injeção opcional | G03 |
| DEC-42 | Conversões escalares verificadas; aproximar/truncar/tentar_converter | G03 |
| DEC-43 | Opcional discriminado, ausência explícita, sem desempacotamento implícito | G03 |
| DEC-44 | Divisão inteira truncada, resto definido, potência de expoente inteiro, deslocamentos checados | G03 |
| DEC-45 | Listas/mapas homogêneos; união de tipos independente da ordem, contexto para vazios/ausentes | G03 |
| DEC-46 | Coleções por valor, índices verificados, mapa ordenado por inserção e igualdade por conteúdo | G03 |
| DEC-47 | Tupla heterogênea imutável com índice constante; registro nominal inicializado, defaults finais | G03 |
| DEC-48 | Layout canônico de tipos fixos, tag opcional, representação dinâmica pendente da Etapa 08 | G03 |
| DEC-49 | Erros E e falhas F, tradução nativa sem UB, checagens preservadas | G03 |
| DEC-50 | IR tipada única; conversões/checagens inspecionáveis; validação reproduzível de regras | G03 |
| DEC-51 | mostrar/escrever são chamadas intrínsecas heterogêneas; ler/ler_opcional, 0 ou 1 prompt; retorno vazio/texto/opção | G04 |
| DEC-52 | Espaço entre argumentos; mostrar acrescenta LF, escrever não | G04 |
| DEC-53 | Formato de escalares e compostos determinístico, texto isolado bruto, representação aninhada escapada | G04 |
| DEC-54 | Adaptador Windows Unicode largo, UTF-8 estrito em redirecionamento, LF lógico | G04 |
| DEC-55 | ler retorna texto e falha em EOF; ler_opcional só torna EOF ausência | G04 |
| DEC-56 | Leitura de linha, CRLF, preservação de dados e prompt com flush antes de ler | G04 |
| DEC-57 | Escritas parciais progridem sem duplicação, falhas visíveis, flush por chamada | G04 |
| DEC-58 | Avaliação da esquerda para direita, uma vez; mapa verifica duplicação antes do valor do par | G04 |
| DEC-59 | Curto-circuito booleano, inclusive constantes puras; tipos sempre checados | G04 |
| DEC-60 | Lugar de atribuição resolvido/protegido antes do RHS; efetivar após sucesso; falha em mutação conflitante | G04 |
| DEC-61 | Escopos de blocos/iterações; novos vínculos inicializados; alvos léxicos e vida | G04 |
| DEC-62 | se/senão se/senão testam em ordem e executam no máximo um bloco | G04 |
| DEC-63 | enquanto faz teste prévio; continuar retesta, parar não | G04 |
| DEC-64 | repetir N avalia contagem inteira/não negativa uma vez | G04 |
| DEC-65 | repetir até executa corpo antes de teste; condição no escopo envolvente | G04 |
| DEC-66 | intervalo[T] inteiro/semiaberto, passo independente, descritor por valor e avanço seguro | G04 |
| DEC-67 | para com vínculo novo, snapshot lógico, caracteres/pares/elementos tipados e iteração homogênea | G04 |
| DEC-68 | escolher avalia seletor uma vez, rótulos constantes sem duplicação, sem fallthrough | G04 |
| DEC-69 | parar encerra o laço ou escolher mais próximo; continuar avança o laço mais próximo; passar sem efeito; retorno não cruza funções | G04 |
| DEC-70 | Baixar fluxo para IR única com efeitos/destinos/guardas explícitos; validar e reexecutar regressões | G04 |
| DEC-71 | Parâmetros posicionais tipados; resultado anotado se valor, omissão equivale a vazio; sem funções locais/variádicas | G05 |
| DEC-72 | Ambiente de declarações de módulo separado da entrada sintética, sem globais mutáveis | G05 |
| DEC-73 | Resolução léxica por categoria; declaração cria vínculo explícito; parâmetros/frame raiz e blocos com sombras deliberadas | G05 |
| DEC-74 | Catálogo de nomes predefinidos protegidos; chamadas de intrínsecas preservadas | G05 |
| DEC-75 | Avaliação e adaptação de argumentos uma vez e em ordem; passagem de valor e retorno válido | G05 |
| DEC-76 | Formas de retorno dependem do tipo declarado; não fabricar resultado nem usar vazio como valor | G05 |
| DEC-77 | Prova estrutural conservadora de todos os caminhos; separar checagem de código inalcançável e fluxo | G05 |
| DEC-78 | Chave de sobrecarga com tipos canônicos e genéricos alfa-normalizados; retorno/nomes/limites não diferenciam | G05 |
| DEC-79 | Visibilidade uniforme dentro de cada grupo de sobrecarga | G05 |
| DEC-80 | Candidatos por aridade, tipos/contexto e conversões exatas; qualidade por argumento sem executar efeito | G05 |
| DEC-81 | Dominância componente a componente; concreta vence genérica se plano empatado e parâmetros idênticos; sem desempate pelo retorno/corpo | G05 |
| DEC-82 | Argumentos de tipo concretos armazenáveis, especialização explícita completa, sem inferência pelo destino | G05 |
| DEC-83 | Inferência estrutural por evidência rígida prioritária e flexível autônoma; sem união de T contraditórios | G05 |
| DEC-84 | Limite genérico único nominal de interface, argumentos anteriores; satisfação a completar em 06 | G05 |
| DEC-85 | Verificação independente e obrigações dependentes do template; checar vencedor sem tentar candidato inferior | G05 |
| DEC-86 | Especialização estática por identidade e tipos canônicos, compartilhada por aliases/chamadas | G05 |
| DEC-87 | Proibir caminho de instância para outra chave da mesma declaração; manter recursão com chaves fixas | G05 |
| DEC-88 | Inferência de registros por campos fornecidos; padrões de sufixo constantes; dependência inline distinta | G05 |
| DEC-89 | Caminho de módulo derivado do arquivo sob raiz explícita; namespace biblioteca reservado, sem busca de rede | G05 |
| DEC-90 | Verificar grafia, colisão de portabilidade, nomes de dispositivos, identidade física e contenção da resolução Windows | G05 |
| DEC-91 | Aliases locais sem reexportação; privado padrão, exposição pública sem tipo privado; ambiente de definição para genéricos | G05 |
| DEC-92 | Grafo de imports acíclico, sem execução de topo; cada módulo resolvido por identidade | G05 |
| DEC-93 | Constantes/padrões por DAG de dependências, ciclos estruturais rejeitados; locais não são coletados antecipadamente | G05 |
| DEC-94 | Chamadas/retorno/instâncias na única Tatá IR; testes reproduzíveis e inspeção futura | G05 |
| DEC-95 | Classe/interface por referência controlada não nula, identidade lógica; registro por valor, compostos preservam referências componentes | G06 |
| DEC-96 | Categorias de membro, parâmetros/resultado e formas de classe segundo EBNF original, OO opcional | G06 |
| DEC-97 | Campos explicitamente tipados; padrão de construção pura por instância, lista/mapa novos, sem efeitos ou receptor | G06 |
| DEC-98 | Constante de classe estática de compilação, independente dos parâmetros genéricos, sem estado global mutável | G06 |
| DEC-99 | Privado por padrão nos membros, incluindo construtor explícito; requisitos públicos e construtor sintetizado público | G06 |
| DEC-100 | Privado pela declaração; protegido por derivação concreta e restrição de receptor, encadeamento de construtor de base | G06 |
| DEC-101 | Seleção qualificada de membros por tipo estático, sem ocultação herdada ou lookup estático por instância | G06 |
| DEC-102 | este referência do receptor completo; ancestral seletor não valor, chamada de base direta; contextos restritos | G06 |
| DEC-103 | Construção nominal não é cast; sobrecarga de construtor, síntese zero somente sem explícitos e com definição válida | G06 |
| DEC-104 | Encadeamento ancestral primeiro e único (ou zero inserido se válido); ordem base/padrões/corpo, identidade única | G06 |
| DEC-105 | Embargo de referência/método no objeto pendente em toda cadeia; campos só com acesso válido | G06 |
| DEC-106 | Inicialização definida por encontro de caminhos e ponto fixo, retorno construtor sem expressão somente completo | G06 |
| DEC-107 | Falha não publica objeto parcial; limpar recursos efetivamente inicializados sem reverter efeitos externos | G06 |
| DEC-108 | Uma base de classe, múltiplas interfaces, grafos de herança sem ciclos por declaração, união de interfaces | G06 |
| DEC-109 | Métodos normais/estáticos diretos; receptor capturado antes dos argumentos; grupo de tipo estático | G06 |
| DEC-110 | Slot introduzido virtual/abstrata, sobrescrever exige chave/resultado/visibilidade exatos, sem esconder/reabstrair | G06 |
| DEC-111 | Não construir abstrata; concreta completa slots, declaração explícita de abstração | G06 |
| DEC-112 | Requisitos de interface públicos sem corpo, união por chave/resultado e rejeição de conflitos | G06 |
| DEC-113 | Implementação explícita nominal com método público exato, mapa para corpo normal/slot; abstrata exige ao menos declaração | G06 |
| DEC-114 | Subida nominal total, injeção opcional única; sem conversão estrutural ou variância de compostos | G06 |
| DEC-115 | Tentar_converter de referência verificado retorna opcional de mesma identidade; não reinterpretar construtor/cast | G06 |
| DEC-116 | Estender conversibilidade base do ranking de sobrecarga por subtipagem, sem ordem, distância, corpo ou tipo dinâmico | G06 |
| DEC-117 | Igualdade identidade de referências, sem ordenação/formatar implícito/chave/constante de objeto | G06 |
| DEC-118 | Classes/interfaces genéricas nominais, construtor infere pelos parâmetros, especialização e expansão DEC-87 | G06 |
| DEC-119 | Limite genérico satisfeito pela relação nominal T ≤ I, sem boxing obrigatório nem projeção implícita de inferência | G06 |
| DEC-120 | Genéricos próprios apenas métodos normal/estático; estático de classe genérica recebe tipos da classe seguidos dos próprios | G06 |
| DEC-121 | API nominal exportada não expõe bases/assinaturas privadas; corpo e implementação por interface em módulo de definição | G06 |
| DEC-122 | Composição e reserva por identidade/campo lógico, estabilidade perante aliases, snapshots de referências | G06 |
| DEC-123 | Referência quebra dependência inline; ciclos lógicos pós-construção exigem política real de vida em 08 | G06 |
| DEC-124 | Projeção OO na Tatá IR única e inspeção futura; requisitos e testes separados de runtime/desempenho | G06 |
| DEC-125 | Ativar detalhar como construção estática na casca EBNF original, sem novas palavras reservadas | G07 |
| DEC-126 | Catálogo fechado de 11 chaves, valores por átomo simples/texto exato, sem avaliação de cabeçalho | G07 |
| DEC-127 | Namespace de política distinto de nomes/módulos; somente aliases numéricos canônicos | G07 |
| DEC-128 | Mapa raiz total e imutável, herança léxica, automático restaura raiz | G07 |
| DEC-129 | Cabeçalho simultâneo, duplicata e conflito efetivo inválidos mesmo sem incidência | G07 |
| DEC-130 | Escopo ordinário, sem estado de política em execução; destinos de controle preservados | G07 |
| DEC-131 | Definição governa corpo; site governa argumentos/obrigações locais; política acompanha origem na especialização/inline | G07 |
| DEC-132 | Materialização de inteiro autônomo parametrizada por opção; faixa exigida sem fallback | G07 |
| DEC-133 | Decimal autônomo parametrizado; RNE e valor finito inalterados | G07 |
| DEC-134 | Contextos, operadores, conversões e tipos de vínculo têm as regras originais; default não retipa | G07 |
| DEC-135 | Inferência explícita exige anotação em vínculo novo variável/constante local, não para/reatribuição | G07 |
| DEC-136 | Mudança autônoma integra evidências flexíveis e ranking existentes, sem usar custo ou corpo para seleção | G07 |
| DEC-137 | Separar vínculo local (armazenamento) de payload/instância (alocação), site de criação definido | G07 |
| DEC-138 | pilha/dinâmica estritas para materialização; prova/eliminável ou diagnóstico, vida a fechar em 08 | G07 |
| DEC-139 | copiar/mover são planos de aquisição por valor, não troca de identidade/semântica nem origem invalidada | G07 |
| DEC-140 | Representação interna de agregados elegíveis não altera tipo nominal/ABI, adaptações obrigatórias | G07 |
| DEC-141 | Layout compacto fixo recursivo, ordem e bits preservados, sem padding, acesso seguro e exclusão de dinâmicos | G07 |
| DEC-142 | Disciplina de erros automático/propagar/explícito, sem captura/ausência silenciosa | G07 |
| DEC-143 | Resumos conservadores de falhas/obrigações por operação e no site de chamada, vida/limpeza a fechar em 08 | G07 |
| DEC-144 | Objetivo equilibrada/velocidade/tamanho como preferência; nenhuma veda opcional, nunca validação | G07 |
| DEC-145 | Guardas manter/eliminar_com_prova; sem prova manter, conflito estático, certificado válido obrigatório | G07 |
| DEC-146 | Incorporação preferir/exigir/evitar, respeitar alvo, efeitos, vida e políticas de origem | G07 |
| DEC-147 | Uma Tatá IR e projeção semântica determinística, distinguir metadados físicos/de elaboração | G07 |
| DEC-148 | Equivalência de operações/contextos iguais e CFG/escopos pertinentes, digest apenas auditoria; cache de artefato inclui plano | G07 |
| DEC-149 | Inspeção offline, fases/estados/causas/evidências/origens, distinguir parcial, planejado e efetivo | G07 |
| DEC-150 | Diagnósticos E0701–09 e critérios de conformidade; nenhuma segurança física/benchmark inferidos a partir de modelo | G07 |
| DEC-151 | Híbrido direto/posse inferida + RC forte + coleta seletiva de ciclos | G08 |
| DEC-152 | Contagem por ocorrência ativa, raízes/pins/temporários, retenções/transferências verificadas | G08 |
| DEC-153 | Slots/máscaras e cleanup em todos canais, drop iterativo, sem destrutores de autor | G08 |
| DEC-154 | COW de lista/mapa e texto imutável; identidade de classe não clonada | G08 |
| DEC-155 | Preparação falível e commit sem falha, nested COW/move/copy estritos, snapshot | G08 |
| DEC-156 | Reserva lógica de raiz/seletores, conflito F0407 preciso, pin e re-resolução | G08 |
| DEC-157 | MAX_BLOCO 2^63−1, tamanho/stride/capacidade/RC verificados | G08 |
| DEC-158 | Heap Win32, dados imortais, linkage modular mínimo | G08 |
| DEC-159 | Handles controlados 8B e interface 16B, cabeçalho base 24B e prefixo rastreável 32B anterior ao handle | G08 |
| DEC-160 | Layout canônico de tipos dinâmicos/intervalo/objeto, base-prefixo estável, adaptadores | G08 |
| DEC-161 | Textos UTF-8 imutáveis e listas contíguas com comprimento/capacidade | G08 |
| DEC-162 | Mapa ordenado por entradas, baldes/tumbas, hashing local e capacidade checked | G08 |
| DEC-163 | Pilha: cota/limites reais, prova de frame final, cobrança pré-ingresso, margem de erro | G08 |
| DEC-164 | Não escape de nó pilha, não alvo de aresta gerenciada, strict vs auto sem fallback oculto | G08 |
| DEC-165 | Universo de coleta H publicado/rastreável/heap, roots pendentes/pilha externos | G08 |
| DEC-166 | Saldo/fecho e varredura de D, desligar conjunto antes de free, filas sem alocação | G08 |
| DEC-167 | Suspeita/dívida/pontos seguros 256/4096, retry único e coleta final | G08 |
| DEC-168 | Publicação/limpeza de pendente e CFG must de capturas/construção | G08 |
| DEC-169 | Falhas recuperáveis definidas vs fatal de recurso vs I/externa; nenhuma captura de AV | G08 |
| DEC-170 | Gramática aditiva v0.8.0 ativa quatro reservas da 02, uma captura/finalmente | G08 |
| DEC-171 | falha imutável e selada por valor, membros PT-BR/binder, termos protegidos | G08 |
| DEC-172 | lançar texto, falha ou relançar lexical, efeitos da avaliação preservados | G08 |
| DEC-173 | N/R/P/C/F/X, finally nas saídas não fatais, secundária bounded e fatal skip | G08 |
| DEC-174 | Disciplina explícita de recuperáveis e fatal separado, efeito/resumo conservador | G08 |
| DEC-175 | ABI interna de status e slots ativos, aquisição caller/callee e fast path provada | G08 |
| DEC-176 | Pacote falha 32B sem alocação de exceção, códigos de saída 0/1/2/3 | G08 |
| DEC-177 | Lowering LLVM sem UB/poison indevidos e prova/guarda verificada após passes | G08 |
| DEC-178 | v1 sequencial; domínios isolados/mensagens e concorrência segura futura | G08 |
| DEC-179 | B01–B10, critérios e metodologia fixados; não reduzir MET-01–11 | G08 |
| DEC-180 | Prototipagem/validação delimitada; riscos Windows, ABI, provas, leak-check e performance explícitos | G08 |
| DEC-181 | Manter gramática, nomes protegidos, tipos e mecanismos das etapas 01–08; biblioteca só acrescenta módulos/contratos | G09 |
| DEC-182 | 7 módulos essenciais/120 assinaturas/5 registros/2 constantes; catálogo versionado; console núcleo sem duplicação | G09 |
| DEC-183 | Duas raízes, biblioteca importa somente namespace próprio, catálogo/façades autenticados no kit; sem FFI pública | G09 |
| DEC-184 | Código/link por alcance, especializações necessárias; sem init/import de módulos futuros | G09 |
| DEC-185 | Efeitos, propriedade, slots e falhas comuns; contexto detalhar mantém regras; novos F0901–06 recuperáveis | G09 |
| DEC-186 | Matemática: 48 assinaturas e bits de constantes, domínio, RNE/zeros exatos | G09 |
| DEC-187 | Textos: 14 assinaturas, escalares e Unicode16 explícito, sem normalização/locale implícitos | G09 |
| DEC-188 | Coleções: 18 assinaturas, novas por valor, mapas ordem de inserção e sort estável | G09 |
| DEC-189 | Caminhos: 8 assinaturas, recorte lexical Windows local e snapshot do cwd; sem prova de sandbox | G09 |
| DEC-190 | Arquivos/pastas síncronos sem handles públicos; limites, criar exclusivo, sobrescrever explícito, sem recursão/rollback | G09 |
| DEC-191 | Adaptadores Win32 verificam identidade física/componentes/TOCTOU; falhar fechado, validação real bloqueadora | G09 |
| DEC-192 | Tempo gregoriano UTC, registros comuns revalidados, monotônico separado | G09 |
| DEC-193 | Manifesto JSON versão 1 com edição/alvo, entrada e pins exatos, JSON canônico | G09 |
| DEC-194 | ID autor.nome e formato .tatapacote fonte, ZIP recortado/limites e sem scripts/bins | G09 |
| DEC-195 | Hash de bytes não é autenticação; cache por digest, sem rede/execução/hook | G09 |
| DEC-196 | DFS determinístico local, um pin por ID, conflitos/ciclos rejeitados, trava tipada | G09 |
| DEC-197 | Montagem em vista única, prefixos e dependências diretas, sem terceira raiz | G09 |
| DEC-198 | Staging, publicação verificada, manifesto+trava com recovery e sem promessa de atomicidade dupla | G09 |
| DEC-199 | Driver único em Rust; CLI PT-BR ASCII; seleção explícita, sem geração/execução automática | G09 |
| DEC-200 | Status distintos da CLI/exe, diag E0901–13 PT-BR, stdout/stderr, inspeção preservada | G09 |
| DEC-201 | Formatador lossless/CST idempotente, gravação explícita e comparação de snapshot | G09 |
| DEC-202 | VS Code declarativo + LSP local opcional, stdio/UTF-16, tarefas explícitas confiáveis | G09 |
| DEC-203 | Depurador após núcleo (1.1 proposta) via DAP local e pontos seguros; sem attach/eval | G09 |
| DEC-204 | Kit portátil/instalador offline, toolchain/backend fixados, componentes auditados e opcionais separados | G09 |
| DEC-205 | Banco SQLite, rede Windows, GUI/gráficos/jogos/áudio separados e dependências compartilhadas como propostas futuras | G09 |
| DEC-206 | Sem novos resultados de performance; preservar MET-01–11 e gates ACE09 | G09 |
| DEC-207 | Modelos em memória, resultados reproduzíveis e limites explícitos; não declarar implementação nativa | G09 |
| DEC-208 | Gramática e vocabulário | G10 |
| DEC-209 | Nomes, módulos e predefinidos | G10 |
| DEC-210 | Unicode, posições e aviso | G10 |
| DEC-211 | Tipos, falha e predicados estruturais | G10 |
| DEC-212 | Códigos públicos e exibição | G10 |
| DEC-213 | Constantes e inicializadores | G10 |
| DEC-214 | Resumos de falha e biblioteca | G10 |
| DEC-215 | Fluxo, vida e publicação | G10 |
| DEC-216 | Detalhar e projeção semântica | G10 |
| DEC-217 | Diagnósticos estruturados | G10 |
| DEC-218 | Limites, segurança e caminhos | G10 |
| DEC-219 | Escopo e evolução | G10 |
| DEC-220 | Evidência e conformidade | G10 |
| DEC-221 | Encerramento da etapa | G10 |

## Histórico desta edição

| Versão | Data | Descrição |
|---|---|---|
| 1.0.0 | 10/12/2026 | Etapa 10: consolidou 01–09, gramática idêntica à 08 nas produções, C01–C14, casos, critérios e plano; nenhuma implementação/benchmark Tatá fictícios. |
