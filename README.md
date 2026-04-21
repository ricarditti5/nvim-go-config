# Ambiente Neovim para Go (Windows) 🐹🚀

Este projeto é um instalador completo e um manual de sobrevivência para o seu ambiente Neovim focado em Go. Ele não só gera os arquivos de configuração, mas também te ensina a usar o editor e resolver problemas comuns. 

A configuração entrega **LSP (Autocomplete e Erros)**, **Formatação automática**, **Execução de Testes**, **Debug (DAP)** e **Busca avançada**, mantendo a velocidade absurda do Neovim (carregamento sob demanda via *Lazy Loading*).

---

## 🛠️ Parte 1: Instalação à Prova de Falhas

### 1. Pré-requisitos Básicos
Antes de rodar o instalador, garanta que você tem na sua máquina (preferencialmente instalados via `winget` ou `choco`):
- **Go** instalado e configurado no PATH.
- **Neovim** (versão 0.10.0 ou superior).
- **Git** (obrigatório para baixar os plugins).
- Ferramentas de busca: **ripgrep** (`rg`) e **fd**.
- Compilador: **make** (GNU Make) e opcionalmente **CMake**.
- Fonte: Instale e ative uma **Nerd Font** no seu Windows Terminal (recomendado: FiraCode Nerd Font ou JetBrainsMono Nerd Font).

### 2. Gerando as Configurações
1. Clone ou baixe esta pasta.
2. No seu terminal, dentro da pasta do projeto, rode o instalador:
   ```powershell
   go run .
   # Ou execute diretamente: .\nvim-go-installer.exe
   ```
3. O instalador vai checar os pré-requisitos, baixar as ferramentas básicas do Go, criar um backup da sua configuração antiga e instalar a nossa configuração blindada em `%LOCALAPPDATA%\nvim`.

### 3. A Primeira Abertura (MUITO IMPORTANTE!)
O Neovim foi configurado para ser super rápido. Ele só liga as ferramentas pesadas quando você realmente precisa. Por isso, **a primeira abertura deve ser feita diretamente em um arquivo Go**:

1. No terminal, vá até a pasta de algum projeto Go seu e digite:
   ```powershell
   nvim main.go
   ```
2. Ao abrir um arquivo `.go`, o Neovim vai "acordar" os plugins e baixar as coisas no fundo.
3. Para garantir que tudo baixou certo, aperte `Esc` e execute os 3 comandos mágicos:
   - **`:Mason`** → Abre o painel. Veja se o `gopls` e outros estão com um "✓" verde (indicando sucesso). Aperte `q` para sair.
   - **`:TSUpdate`** → Atualiza as cores de sintaxe de todas as linguagens.
   - **`:GoInstallBinaries`** → Baixa ferramentas extras de formatação e teste do Go.

Pronto! Feche o Neovim (`Ctrl+Q`) e ele já está 100% pronto para uso profissional.

---

## ⚔️ Parte 2: Guia de Sobrevivência do Neovim

Esqueça o mouse. No Neovim, seus dedos não saem do teclado.

### Modos Básicos
- **Modo Normal:** Onde você passa a maior parte do tempo. Usado para ler, navegar e disparar atalhos. Você sempre volta para cá apertando **`Esc`**.
- **Modo Inserção:** Usado apenas para digitar código. Para entrar nele, aperte **`i`** (repare que aparecerá `-- INSERT --` no rodapé).
- **Modo de Comando:** Usado para executar comandos do sistema. Aperte **`:`** no Modo Normal e o cursor vai pro rodapé inferior.

### Seus Atalhos Exclusivos (Configurados pra você)
Configuramos a tecla **`Espaço`** como seu botão de atalho principal (Leader). Além disso, adicionamos os atalhos clássicos aos quais você já está acostumado:

| Ação | Atalho | Onde funciona |
|---|---|---|
| **Salvar Arquivo** | `Ctrl + S` | Em qualquer modo |
| **Fechar Janela** | `Ctrl + Q` | Em qualquer modo |
| **Voltar ao Modo Normal** | `Esc` | Modo de Inserção / Telas |
| **Navegador de Arquivos** | `Espaço` e depois `e` | Modo Normal |
| **Buscar Arquivo pelo Nome** | `Espaço` e depois `f` `f` | Modo Normal |
| **Buscar Palavra no Projeto** | `Espaço` e depois `f` `g` | Modo Normal |
| **Fazer Commits (LazyGit)** | `Espaço` e depois `g` `g` | Modo Normal |

### Funcionalidades de Go no Dia a Dia
- **Autocomplete:** Aparece sozinho quando você está no Modo de Inserção. Se não aparecer, force-o com `Ctrl + Espaço`. Navegue com `Tab` ou setas, e confirme com `Enter`.
- **Ir para a Definição:** Coloque o cursor em cima de uma função/variável e aperte **`g` `d`**.
- **Ler Documentação:** Coloque o cursor sobre a função e aperte **`K`** (K maiúsculo).
- **Rodar Teste daquela função:** Aperte `Espaço` `g` `t`.
- **Debug:** Coloque um Breakpoint com `Espaço` `d` `b` e inicie o debug com `F5`.

---

## 🚨 Parte 3: Solução de Problemas (Troubleshooting)

Se algo der errado, a resposta provavelmente está aqui. Estes são os problemas mais comuns que você pode enfrentar e como resolvê-los em 10 segundos:

#### 1. Erro: `Not an editor command: TSUpdate` ou `GoInstallBinaries`
**Motivo:** Você abriu um Neovim vazio (`[No Name]`). Graças ao *Lazy Loading*, os plugins pesados estão desligados.
**Solução:** Feche o Neovim (`Ctrl+Q`). Abra novamente passando um arquivo: `nvim arquivo.go`. Agora os plugins vão acordar e os comandos vão existir.

#### 2. Erro: `E21: Cannot make changes, 'modifiable' is off` ao tentar digitar
**Motivo:** Você tentou digitar (entrar no modo de inserção) dentro de uma janelinha que serve apenas para mostrar avisos (ex: *Lualine Notices*). 
**Solução:** Você não pode editar essas janelas. Aperte `Esc` para voltar ao Modo Normal e depois aperte **`q`** ou `Ctrl+Q` para fechar essa janelinha de aviso.

#### 3. Erro: `Not an editor command: Manson` (ou digitou comando e apareceu no código)
**Motivo:** Se o texto `:Manson` ou `:TSUpdate` apareceu no meio do seu código, você tentou rodar o comando enquanto estava no Modo de Inserção. Se rodou o comando lá embaixo e deu erro `E492`, você digitou o nome errado.
**Solução:** Sempre aperte `Esc` primeiro para ir ao Modo Normal. Depois aperte `:` para ir ao rodapé. Digite o comando EXATO (ex: `Mason`, sem a letra N no meio) e dê Enter. Lembre-se: O Neovim diferencia maiúsculas de minúsculas!

#### 4. Erro Vermelho na Abertura: `Failed to connect to github.com port 443 (Timeout)`
**Motivo:** A sua internet deu uma pequena oscilada ou o GitHub estava instável no momento em que o Neovim tentava baixar um plugin.
**Solução:** É muito fácil. Aperte `Esc`, digite `:Lazy` e dê Enter. Quando a tela de plugins abrir, aperte a letra **`S`** maiúscula para forçar uma Sincronização. Ele vai tentar baixar novamente. Pode repetir até tudo ficar verde.

#### 5. Erro ao abrir: `module 'nvim-treesitter.configs' not found`
**Motivo:** Resultado de uma conexão que caiu no meio do download. O Neovim acha que o plugin instalou porque a pasta existe, mas ela está vazia/corrompida por dentro. O botão de Sync não funciona aqui.
**Solução:** 
1. Feche o Neovim totalmente.
2. Abra seu terminal (PowerShell) e rode o comando para deletar a pasta corrompida: 
   `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\nvim-data\lazy\nvim-treesitter" -ErrorAction SilentlyContinue`
3. Abra o Neovim novamente e ele baixará a pasta do zero de forma limpa.

#### 6. Mensagem Amarela: `The require('lspconfig') "framework" is deprecated`
**Motivo:** É apenas um aviso amigável dos criadores do plugin avisando que em versões futuras do Neovim eles vão mudar a forma como o código interno deles funciona.
**Solução:** Absolutamente nada. Não é um erro, apenas ignore!

#### 7. Erro Vermelho ao Salvar: `attempt to call field '_str_utfindex_enc'`
**Motivo:** O plugin de terceiros `lsp-inlayhints.nvim` não funciona no Neovim v0.10+.
**Solução:** Esse problema já foi **corrigido** no instalador atual (o plugin inútil foi removido). Se o problema ressurgir, apenas atualize seu código com o `nvim-go-installer.exe` mais recente.

---
*Criado com ódio a editores pesados e amor a produtividade extrema!*
