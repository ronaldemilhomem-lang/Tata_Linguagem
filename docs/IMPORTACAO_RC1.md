# Importação do protótipo 1.0.0-rc.1

Origem: `Tata_Compilador_Windows_x64_1.0.0-rc.1.zip` (SHA-256 `1ec544eda3b552f8223815a55bacd3ddcb9a1410c018792a199d41458085bec2`).

A importação de código é parcial. Os arquivos presentes em `compilador/` e `extensao-vscode/` ainda não constituem uma compilação completa do repositório. Não confundir o protótipo Go/C++ com a arquitetura normativa Rust/LLVM.

Validação local da cópia integral extraída: `go build` em Linux concluído; 10/10 testes unitários Node da extensão VS Code aprovados; teste de inspeção semântica parcial aprovado. Os comandos `--version` e `versão` foram rejeitados com TATA-E0911. Não houve validação de instalação em Windows nem execução de toda a suíte de conformidade neste turno. A validação local não equivale a testes do conteúdo parcial publicado.

Pendente: importar os demais fontes, runtime, casos de teste, exemplos, catálogo e extensão 0.2.0; verificar a integridade da importação e testar em Windows x64. Binários e instalador devem ser tratados separadamente da árvore de código, com revisão de licença e distribuição. O ambiente de arquivos não dispõe de acesso Git de rede, e o conector GitHub não aceita diretamente o caminho local de um ZIP.
