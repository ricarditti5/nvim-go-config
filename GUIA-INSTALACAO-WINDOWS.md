# 🪟 Guia de Instalação — Neovim Go Dev (Windows)

Ambiente completo de desenvolvimento Go no Neovim para Windows, com LSP,
autocomplete, debug, testes, formatação automática e muito mais.

---

## O que será instalado

| Categoria | Ferramentas |
|-----------|-------------|
| **Editor** | Neovim ≥ 0.10 |
| **LSP** | gopls, golangci-lint-langserver, lua_ls, jsonls |
| **Formatação** | gofumpt, goimports, conform.nvim |
| **Autocomplete** | nvim-cmp, LuaSnip, friendly-snippets |
| **Debug** | Delve (dlv), nvim-dap, nvim-dap-go, nvim-dap-ui |
| **Testes** | neotest, neotest-go |
| **Go tools** | gomodifytags, gotests, govulncheck, impl |
| **Busca** | Telescope + fzf-native |
| **UI** | Catppuccin, lualine, bufferline, nvim-tree |
| **Git** | gitsigns, LazyGit |
| **Extras** | which-key, trouble, todo-comments, Treesitter |

---

## Pré-requisitos mínimos

Antes de rodar o installer, garanta que o sistema tem:

### 1. Windows Terminal (recomendado)
```powershell
winget install Microsoft.WindowsTerminal
```

### 2. PowerShell 7+
```powershell
winget install Microsoft.PowerShell
```
> Abra sempre o Windows Terminal com **PowerShell 7** (não o PowerShell 5 padrão).

### 3. Go 1.21+
```powershell
winget install GoLang.Go
```
Após instalar, **feche e reabra o terminal** para o PATH ser atualizado.
Confirme: `go version`

### 4. Neovim 0.10+
```powershell
winget install Neovim.Neovim
```
Confirme: `nvim --version`

### 5. Git
```powershell
winget install Git.Git
```

### 6. Ripgrep (busca dentro de arquivos)
```powershell
winget install BurntSushi.ripgrep.MSVC
```

### 7. fd (busca de arquivos)
```powershell
winget install sharkdp.fd
```

### 8. CMake (para compilar telescope-fzf-native)
```powershell
winget install Kitware.CMake
```

### 9. Make (para alguns plugins)
```powershell
winget install GnuWin32.Make
# OU via Chocolatey:
choco install make
```

### 10. Nerd Font ⚠️ OBRIGATÓRIO para ícones

1. Acesse https://www.nerdfonts.com/font-downloads
2. Baixe **JetBrainsMono Nerd Font** (recomendado)
3. Extraia e instale as fontes `.ttf` (clique direito → Instalar para todos os usuários)
4. No Windows Terminal: `Configurações → Perfil PowerShell → Aparência → Fonte` → selecione `JetBrainsMono Nerd Font`

---

## Instalação com o installer

### Opção A — Instalação completa (recomendado)

```powershell
# 1. Baixe o nvim-go-installer.exe

# 2. No PowerShell 7 (como administrador):
.\nvim-go-installer.exe --install-deps
```

O installer irá:
- ✓ Verificar todos os pré-requisitos
- ✓ Instalar Go tools (`gopls`, `gofumpt`, `dlv`, etc.)
- ✓ Gerar todos os arquivos de config em `%LOCALAPPDATA%\nvim\`
- ✓ Fazer backup automático de config existente

### Opção B — Apenas gerar a configuração (já tem tudo instalado)

```powershell
.\nvim-go-installer.exe --only-config
```

### Outras flags disponíveis

| Flag | Descrição |
|------|-----------|
| `--install-deps` | Tenta instalar dependências via winget |
| `--skip-checks` | Pula verificação de pré-requisitos |
| `--skip-go-tools` | Não instala Go tools |
| `--only-config` | Apenas gera os arquivos Neovim |
| `--help` | Mostra ajuda |

---

## Instalação manual (sem o .exe)

Se preferir fazer manualmente:

### Passo 1 — Instalar Go tools

```powershell
go install golang.org/x/tools/gopls@latest
go install mvdan.cc/gofumpt@latest
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/fatih/gomodifytags@latest
go install github.com/cweill/gotests/gotests@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
go install github.com/josharian/impl@latest
```

### Passo 2 — Criar estrutura de pastas

```powershell
$nvim = "$env:LOCALAPPDATA\nvim"
New-Item -ItemType Directory -Force -Path "$nvim\lua\config"
New-Item -ItemType Directory -Force -Path "$nvim\lua\plugins"
```

### Passo 3 — Copiar os arquivos da configuração

Copie os arquivos do pacote `.zip` gerado para `%LOCALAPPDATA%\nvim\`.

### Passo 4 — Primeiro boot do Neovim

```powershell
nvim
```

O lazy.nvim será instalado automaticamente e em seguida instalará todos os plugins.
Aguarde a instalação terminar (pode demorar 2–5 minutos na primeira vez).

### Passo 5 — Finalizar dentro do Neovim

```
:MasonUpdate
:TSUpdate
:GoInstallBinaries
```

Depois **reinicie o Neovim**. Tudo estará funcionando.

---

## Estrutura gerada

```
%LOCALAPPDATA%\nvim\
├── init.lua
└── lua\
    ├── config\
    │   ├── options.lua      ← configurações do editor
    │   ├── keymaps.lua      ← todos os atalhos
    │   └── lazy.lua         ← gerenciador de plugins
    └── plugins\
        ├── ui.lua           ← tema, statusline, file tree
        ├── telescope.lua    ← busca fuzzy
        ├── treesitter.lua   ← syntax highlighting + text objects
        ├── lsp.lua          ← gopls + mason
        ├── completion.lua   ← autocomplete + snippets
        ├── go.lua           ← go.nvim + debug + testes
        └── extras.lua       ← autopairs, lazygit, terminal, etc.
```

---

## Referência de atalhos

> Leader = `<Space>`

### Navegação e busca

| Atalho | Ação |
|--------|------|
| `<Space>ff` | Buscar arquivos no projeto |
| `<Space>fg` | Grep em todos os arquivos |
| `<Space>fb` | Listar buffers abertos |
| `<Space>fr` | Arquivos abertos recentemente |
| `<Space>fs` | Símbolos do arquivo atual |
| `<Space>e`  | Abrir/fechar file tree |
| `<Space>E`  | Revelar arquivo atual no tree |

### LSP

| Atalho | Ação |
|--------|------|
| `gd` | Ir para definição |
| `gD` | Ir para declaração |
| `gr` | Ver todas as referências |
| `gi` | Ver implementações |
| `gt` | Ver tipo |
| `K` | Documentação (hover) |
| `<Ctrl-k>` | Signature help |
| `<Space>rn` | Renomear símbolo |
| `<Space>ca` | Code actions |
| `[d` / `]d` | Navegar entre diagnósticos |
| `<Space>dl` | Detalhe do diagnóstico |

### Go específico

| Atalho | Ação |
|--------|------|
| `<Space>gt` | Rodar testes |
| `<Space>gT` | Testar arquivo atual |
| `<Space>gc` | Ver coverage |
| `<Space>gi` | Organizar imports |
| `<Space>ge` | Inserir `if err != nil` |
| `<Space>gfs` | Preencher campos da struct |
| `<Space>gat` | Adicionar struct tags |
| `<Space>gar` | Alternar entre impl e test |
| `<Space>lf` | Formatar arquivo (gofumpt) |

### Debug (DAP + Delve)

| Atalho | Ação |
|--------|------|
| `<F5>` | Iniciar / continuar debug |
| `<F10>` | Step over |
| `<F11>` | Step into |
| `<F12>` | Step out |
| `<Space>db` | Toggle breakpoint |
| `<Space>du` | Toggle UI do debugger |
| `<Space>dt` | Debug o teste sob o cursor |

### Testes (Neotest)

| Atalho | Ação |
|--------|------|
| `<Space>tn` | Rodar teste mais próximo |
| `<Space>tf` | Rodar todos os testes do arquivo |
| `<Space>ts` | Painel de testes |
| `<Space>to` | Output dos testes |

### Splits e buffers

| Atalho | Ação |
|--------|------|
| `<Space>sv` | Split vertical |
| `<Space>sh` | Split horizontal |
| `Ctrl-h/j/k/l` | Navegar entre splits |
| `Shift-l` | Próximo buffer |
| `Shift-h` | Buffer anterior |
| `<Space>bd` | Fechar buffer |

### Utilitários

| Atalho | Ação |
|--------|------|
| `<Space>gg` | LazyGit |
| `<Space>tt` | Terminal flutuante (PowerShell) |
| `<Space>xx` | Lista de diagnósticos (Trouble) |
| `<Space>ft` | Listar TODOs do projeto |
| `<Esc>` | Limpar highlight de busca |

### Snippets Go (modo insert)

| Trigger | Expande para |
|---------|-------------|
| `ife` + Tab | `if err != nil { return err }` |
| `fm` + Tab | `func main() { }` |
| `lp` + Tab | `log.Printf("...", ...)` |
| `fe` + Tab | `fmt.Errorf("...: %w", err)` |

---

## Solução de problemas comuns no Windows

### ❌ Ícones aparecem como quadrados
→ A Nerd Font não está configurada no terminal. Veja a seção **Nerd Font** acima.

### ❌ `telescope-fzf-native` não compila
→ Instale CMake: `winget install Kitware.CMake`
→ Dentro do Neovim: `:Lazy build telescope-fzf-native.nvim`

### ❌ gopls não inicia
→ Confirme que `gopls` está no PATH: `gopls version`
→ Se não estiver: `go install golang.org/x/tools/gopls@latest`
→ Verifique se `%USERPROFILE%\go\bin` está no PATH:
   `[System.Environment]::SetEnvironmentVariable("PATH", $env:PATH + ";$env:USERPROFILE\go\bin", "User")`

### ❌ Delve (debug) não funciona
→ Execute como administrador na primeira vez
→ Ou desabilite o Windows Defender para o `dlv.exe`

### ❌ Terminal abre cmd ao invés de PowerShell
→ Confirme que `pwsh` está instalado: `pwsh --version`
→ Se não: `winget install Microsoft.PowerShell`

### ❌ `make` não encontrado (erro ao compilar plugins)
→ `winget install GnuWin32.Make` e reinicie o terminal

### ❌ Formatação não roda ao salvar
→ Confirme: `gofumpt --version` e `goimports` no PATH
→ Dentro do Neovim: `:ConformInfo`

---

## Verificar se tudo está OK

Abra um arquivo `.go` e execute:

```
:checkhealth          ← diagnóstico geral do Neovim
:LspInfo              ← confirmar gopls conectado
:Mason                ← ver LSPs instalados
:GoInstallBinaries    ← instalar ferramentas Go faltando
```

---

## Atualizar tudo

```
:Lazy update          ← atualiza plugins
:MasonUpdate          ← atualiza LSPs
:TSUpdate             ← atualiza parsers
```

---

*Configuração gerada por nvim-go-installer — github-ready, Windows-native.*
