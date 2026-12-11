# Portões de lançamento — 1.0.0-rc.1

O número 1.0.0-rc.1 identifica a preparação do pacote, não uma declaração de conformidade. Os 10 marcos do roteiro experimental foram iniciados, não concluídos integralmente. O plano oficial de compilador (especificacao/PLANO_COMPILADOR.md) tem uma estrutura diferente e permanece normativo.

| Área | Estado / requisito antes da versão estável |
|---|---|
| Backend | Go + C++17/GCC provisórios; Rust + LLVM/LLD e IR oficial pendentes |
| Semântica | Genéricos, registros, constantes dependentes, resolução completa, exceções e conformidade de tipos pendentes |
| Memória | Referências acíclicas, sem coletor de ciclos; escape, layout e ABI oficiais pendentes |
| Detalhamento | Políticas físicas e otimização local incompletas; inspeção semântica parcial |
| Biblioteca | 43/120 assinaturas expostas; 77 pendentes, incluindo I/O seguro por handles Win32 |
| Ecossistema | Manifestos, pacotes offline com trava, formatador, LSP e depurador pendentes |
| Windows | Executar instalador, extensão e compilação em Windows 11 x64 limpo; validar Unicode, dependências PE, offline e remoção |
| Segurança | Executar conformidade normativa completa, fuzzing, instrumentação e teste de falhas, auditoria de TOCTOU e caminhos |
| Desempenho | Microbenchmark exploratório histórico; B01–B10 e MET-01–11 pendentes |
| Distribuição | Licença própria aprovada pelo responsável, SBOM completo, kit GCC offline licenciado ou backend final, assinatura e testes de instalação |

Não publicar como estável nem marcar gates G01–G11 como aprovados sem evidência. Relatórios antigos são históricos. Não há licença de código aberta própria definida automaticamente nesta versão.
