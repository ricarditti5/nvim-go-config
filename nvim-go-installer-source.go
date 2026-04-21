package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// ─── Cores ANSI ───────────────────────────────────────────────────────────────

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[97m"
	colorBold   = "\033[1m"
)

// ─── Helpers de output ────────────────────────────────────────────────────────

func header(msg string) {
	fmt.Printf("\n%s%s╔══════════════════════════════════════════════════════╗%s\n", colorBold, colorBlue, colorReset)
	padded := fmt.Sprintf("  %s", msg)
	fmt.Printf("%s%s║ %-52s║%s\n", colorBold, colorBlue, padded, colorReset)
	fmt.Printf("%s%s╚══════════════════════════════════════════════════════╝%s\n\n", colorBold, colorBlue, colorReset)
}

func step(msg string) {
	fmt.Printf("%s%s  ➜%s  %s\n", colorBold, colorCyan, colorReset, msg)
}

func success(msg string) {
	fmt.Printf("%s  ✓%s  %s\n", colorGreen, colorReset, msg)
}

func warn(msg string) {
	fmt.Printf("%s  ⚠%s  %s\n", colorYellow, colorReset, msg)
}

func fail(msg string) {
	fmt.Printf("%s  ✗%s  %s\n", colorRed, colorReset, msg)
}

func info(msg string) {
	fmt.Printf("%s  ℹ%s  %s\n", colorPurple, colorReset, msg)
}

func separator() {
	fmt.Printf("%s  ──────────────────────────────────────────────────────%s\n", colorBlue, colorReset)
}

// ─── Utilitários do sistema ───────────────────────────────────────────────────

func commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runCommandSilent(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func getCommandVersion(cmd string, args ...string) string {
	out, err := runCommandSilent(cmd, args...)
	if err != nil {
		return ""
	}
	lines := strings.Split(out, "\n")
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0])
	}
	return out
}

func nvimConfigDir() string {
	// Windows: %LOCALAPPDATA%\nvim
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Local")
	}
	return filepath.Join(localAppData, "nvim")
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func canWriteToDir(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	probe := filepath.Join(dir, ".nvim-go-installer-write-test")
	if err := os.WriteFile(probe, []byte("ok"), 0644); err != nil {
		return err
	}
	return os.Remove(probe)
}

func canReachGitHub() bool {
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get("https://github.com")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 500
}

func canReachGitHubSSH() bool {
	conn, err := net.DialTimeout("tcp", "github.com:443", 5*time.Second)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// ─── Verificação de pré-requisitos ────────────────────────────────────────────

type Requirement struct {
	Name    string
	Cmd     string
	Version []string
	Install string
}

func checkRequirements() bool {
	header("Verificando Pré-requisitos")

	requirements := []Requirement{
		{
			Name:    "Neovim >= 0.10",
			Cmd:     "nvim",
			Version: []string{"--version"},
			Install: "winget install Neovim.Neovim",
		},
		{
			Name:    "Go >= 1.25",
			Cmd:     "go",
			Version: []string{"version"},
			Install: "winget install GoLang.Go",
		},
		{
			Name:    "Git",
			Cmd:     "git",
			Version: []string{"--version"},
			Install: "winget install Git.Git",
		},
		{
			Name:    "ripgrep (rg)",
			Cmd:     "rg",
			Version: []string{"--version"},
			Install: "winget install BurntSushi.ripgrep.MSVC",
		},
		{
			Name:    "fd",
			Cmd:     "fd",
			Version: []string{"--version"},
			Install: "winget install sharkdp.fd",
		},
		{
			Name:    "make",
			Cmd:     "make",
			Version: []string{"--version"},
			Install: "winget install GnuWin32.Make  (ou instale via chocolatey: choco install make)",
		},
	}

	allOk := true
	for _, req := range requirements {
		if commandExists(req.Cmd) {
			ver := getCommandVersion(req.Cmd, req.Version...)
			short := ver
			if len(short) > 40 {
				short = short[:40] + "..."
			}
			success(fmt.Sprintf("%-20s %s%s%s", req.Name, colorCyan, short, colorReset))
		} else {
			fail(fmt.Sprintf("%-20s NÃO ENCONTRADO", req.Name))
			info(fmt.Sprintf("  Instalar com: %s%s%s", colorYellow, req.Install, colorReset))
			allOk = false
		}
	}

	// Node.js é opcional mas recomendado
	separator()
	if commandExists("node") {
		ver := getCommandVersion("node", "--version")
		success(fmt.Sprintf("%-20s %s%s%s (opcional, recomendado)", "Node.js", colorCyan, ver, colorReset))
	} else {
		warn("Node.js não encontrado (opcional, alguns formatters podem falhar)")
		info("  Instalar: winget install OpenJS.NodeJS.LTS")
	}

	separator()
	configDir := nvimConfigDir()
	if err := canWriteToDir(configDir); err != nil {
		fail("Permissão de escrita na pasta de config do Neovim")
		info(fmt.Sprintf("  Pasta: %s", configDir))
		info("  Execute o terminal como administrador ou ajuste permissões da pasta.")
		allOk = false
	} else {
		success("Permissão de escrita na pasta de config do Neovim")
	}

	if canReachGitHubSSH() && canReachGitHub() {
		success("Conectividade com github.com (HTTPS 443)")
	} else {
		warn("Conectividade com github.com instável ou indisponível")
		info("  Sem acesso ao GitHub, o lazy.nvim não conseguirá baixar plugins.")
	}

	return allOk
}

// ─── Instalação de Go tools ────────────────────────────────────────────────────

type GoTool struct {
	Name    string
	Package string
}

func installGoTools() {
	header("Instalando Go Tools")

	tools := []GoTool{
		{"gopls (LSP oficial Go)", "golang.org/x/tools/gopls@latest"},
		{"gofumpt (formatter)", "mvdan.cc/gofumpt@latest"},
		{"goimports (imports)", "golang.org/x/tools/cmd/goimports@latest"},
		{"delve (debugger)", "github.com/go-delve/delve/cmd/dlv@latest"},
		{"golangci-lint (linter)", "github.com/golangci/golangci-lint/cmd/golangci-lint@latest"},
		{"gomodifytags (struct tags)", "github.com/fatih/gomodifytags@latest"},
		{"gotests (gerar testes)", "github.com/cweill/gotests/gotests@latest"},
		{"govulncheck (segurança)", "golang.org/x/vuln/cmd/govulncheck@latest"},
		{"impl (gerar interfaces)", "github.com/josharian/impl@latest"},
	}

	for _, tool := range tools {
		step(fmt.Sprintf("Instalando %s...", tool.Name))
		err := runCommand("go", "install", tool.Package)
		if err != nil {
			warn(fmt.Sprintf("Falha ao instalar %s: %v", tool.Name, err))
		} else {
			success(tool.Name)
		}
	}
}

// ─── Geração dos arquivos de config ───────────────────────────────────────────

func generateConfigs() {
	header("Gerando Configuração do Neovim")

	configDir := nvimConfigDir()
	step(fmt.Sprintf("Diretório de config: %s%s%s", colorCyan, configDir, colorReset))

	// Backup da config existente
	if _, err := os.Stat(configDir); err == nil {
		backupDir := configDir + ".bak_" + time.Now().Format("20060102_150405")
		warn(fmt.Sprintf("Config existente encontrada. Backup em: %s", backupDir))
		if err := os.Rename(configDir, backupDir); err != nil {
			// Em alguns cenários no Windows (arquivos em uso, ACL, etc), o rename
			// pode falhar. Em vez de abortar, seguimos e sobrescrevemos apenas os
			// arquivos gerenciados por este instalador.
			warn(fmt.Sprintf("Backup não pôde ser criado (%v). Continuando sem backup.", err))
			warn("Se possível, feche instâncias do Neovim e rode novamente para backup completo.")
		} else {
			success("Backup realizado")
		}
	}

	files := map[string]string{
		"init.lua":                        contentInitLua(),
		"lua/config/options.lua":           contentOptions(),
		"lua/config/keymaps.lua":           contentKeymaps(),
		"lua/config/lazy.lua":              contentLazy(),
		"lua/plugins/ui.lua":               contentUI(),
		"lua/plugins/telescope.lua":        contentTelescope(),
		"lua/plugins/treesitter.lua":       contentTreesitter(),
		"lua/plugins/lsp.lua":              contentLSP(),
		"lua/plugins/completion.lua":       contentCompletion(),
		"lua/plugins/go.lua":               contentGo(),
		"lua/plugins/extras.lua":           contentExtras(),
	}

	paths := make([]string, 0, len(files))
	for relPath := range files {
		paths = append(paths, relPath)
	}
	sort.Strings(paths)

	for _, relPath := range paths {
		content := files[relPath]
		fullPath := filepath.Join(configDir, filepath.FromSlash(relPath))
		if err := writeFile(fullPath, content); err != nil {
			fail(fmt.Sprintf("Erro ao criar %s: %v", relPath, err))
		} else {
			success(relPath)
		}
	}
}

// ─── Instalação via winget (opcional) ─────────────────────────────────────────

func installDependenciesWinget() {
	header("Instalando Dependências via winget")

	packages := []struct {
		Name string
		ID   string
		Cmd  string
	}{
		{"Neovim", "Neovim.Neovim", "nvim"},
		{"ripgrep", "BurntSushi.ripgrep.MSVC", "rg"},
		{"fd", "sharkdp.fd", "fd"},
		{"Git", "Git.Git", "git"},
	}

	for _, pkg := range packages {
		if commandExists(pkg.Cmd) {
			info(fmt.Sprintf("%-12s já instalado, pulando", pkg.Name))
			continue
		}
		step(fmt.Sprintf("Instalando %s...", pkg.Name))
		err := runCommand("winget", "install", "--id", pkg.ID, "-e", "--silent")
		if err != nil {
			warn(fmt.Sprintf("Falha ao instalar %s via winget: %v", pkg.Name, err))
			info("  Tente instalar manualmente e rode o script novamente")
		} else {
			success(pkg.Name)
		}
	}
}

// ─── Conteúdo dos arquivos Neovim ─────────────────────────────────────────────

func contentInitLua() string {
	return `-- ~/.config/nvim/init.lua  (Windows: %LOCALAPPDATA%\nvim\init.lua)
require("config.options")
require("config.keymaps")
require("config.lazy")
`
}

func contentOptions() string {
	return `-- lua/config/options.lua
local opt = vim.opt

opt.number         = true
opt.relativenumber = true
opt.cursorline     = true
opt.signcolumn     = "yes"
opt.scrolloff      = 8
opt.sidescrolloff  = 8

-- Tabs / Indentação (Go usa tabs reais)
opt.tabstop        = 4
opt.shiftwidth     = 4
opt.softtabstop    = 4
opt.expandtab      = false
opt.smartindent    = true

-- Busca
opt.ignorecase = true
opt.smartcase  = true
opt.hlsearch   = true
opt.incsearch  = true

-- Visual
opt.termguicolors = true
opt.wrap          = false
opt.showmode      = false
opt.pumheight     = 10
opt.pumblend      = 10

-- Performance
opt.updatetime = 200
opt.timeoutlen = 300

-- Splits
opt.splitbelow = true
opt.splitright = true

-- Clipboard (Windows: usa o clipboard nativo)
opt.clipboard = "unnamedplus"

-- Undo persistente
opt.undofile = true
opt.undodir  = vim.fn.stdpath("data") .. "\\undo"

-- Encoding Windows
opt.fileencoding = "utf-8"
opt.fileformats  = "unix,dos"

-- Folding (treesitter)
opt.foldmethod = "expr"
opt.foldexpr   = "nvim_treesitter#foldexpr()"
opt.foldenable = false
opt.foldlevel  = 99

-- Shell no Windows: usar PowerShell
if vim.fn.has("win32") == 1 then
  opt.shell      = "pwsh"
  opt.shellcmdflag = "-NoLogo -NoProfile -ExecutionPolicy RemoteSigned -Command"
  opt.shellquote      = ""
  opt.shellxquote     = ""
  opt.shellpipe       = "| Out-File -Encoding UTF8 %s"
  opt.shellredir      = "| Out-File -Encoding UTF8 %s"
end
`
}

func contentKeymaps() string {
	return `-- lua/config/keymaps.lua
local map = vim.keymap.set

vim.g.mapleader      = " "
vim.g.maplocalleader = " "

-- ─── Geral ────────────────────────────────────────────────────────────────────
map("n", "<leader>w",  "<cmd>w<cr>",   { desc = "Salvar" })
map("n", "<leader>q",  "<cmd>q<cr>",   { desc = "Fechar" })
map("n", "<leader>Q",  "<cmd>qa!<cr>", { desc = "Fechar tudo" })
map("n", "<Esc>",      "<cmd>nohlsearch<cr>", { desc = "Limpar busca" })

-- Atalhos tradicionais (Ctrl)
map({ "n", "i", "v" }, "<C-s>", "<cmd>w<cr>", { desc = "Salvar arquivo" })
map({ "n", "i", "v" }, "<C-q>", "<cmd>q<cr>", { desc = "Fechar janela" })

-- Mover linhas em modo visual
map("v", "J", ":m '>+1<CR>gv=gv")
map("v", "K", ":m '<-2<CR>gv=gv")

-- Centralizar cursor
map("n", "<C-d>", "<C-d>zz")
map("n", "<C-u>", "<C-u>zz")
map("n", "n", "nzzzv")
map("n", "N", "Nzzzv")

-- Splits
map("n", "<leader>sv", "<cmd>vsplit<cr>",  { desc = "Split vertical" })
map("n", "<leader>sh", "<cmd>split<cr>",   { desc = "Split horizontal" })
map("n", "<C-h>", "<C-w>h")
map("n", "<C-l>", "<C-w>l")
map("n", "<C-j>", "<C-w>j")
map("n", "<C-k>", "<C-w>k")

-- Buffers
map("n", "<S-l>", "<cmd>bnext<cr>",     { desc = "Próximo buffer" })
map("n", "<S-h>", "<cmd>bprevious<cr>", { desc = "Buffer anterior" })
map("n", "<leader>bd", "<cmd>bdelete<cr>", { desc = "Fechar buffer" })

-- ─── Telescope ────────────────────────────────────────────────────────────────
map("n", "<leader>ff", "<cmd>Telescope find_files<cr>",           { desc = "Buscar arquivos" })
map("n", "<leader>fg", "<cmd>Telescope live_grep<cr>",            { desc = "Grep no projeto" })
map("n", "<leader>fb", "<cmd>Telescope buffers<cr>",              { desc = "Buffers abertos" })
map("n", "<leader>fr", "<cmd>Telescope oldfiles<cr>",             { desc = "Arquivos recentes" })
map("n", "<leader>fs", "<cmd>Telescope lsp_document_symbols<cr>", { desc = "Símbolos" })

-- ─── File Tree ────────────────────────────────────────────────────────────────
map("n", "<leader>e", "<cmd>NvimTreeToggle<cr>",   { desc = "File tree" })
map("n", "<leader>E", "<cmd>NvimTreeFindFile<cr>", { desc = "Revelar arquivo" })

-- ─── LSP ──────────────────────────────────────────────────────────────────────
map("n", "<leader>la", "<cmd>lua vim.lsp.buf.code_action()<cr>",           { desc = "Code actions" })
map("n", "<leader>lr", "<cmd>lua vim.lsp.buf.rename()<cr>",                { desc = "Renomear" })
map("n", "<leader>lf", "<cmd>lua require('conform').format({async=true})<cr>", { desc = "Formatar" })
map("n", "<leader>ld", "<cmd>Telescope diagnostics<cr>",                   { desc = "Diagnósticos" })
map("n", "<leader>li", "<cmd>LspInfo<cr>",                                 { desc = "LSP Info" })

-- ─── Go específico ────────────────────────────────────────────────────────────
map("n", "<leader>gt",  "<cmd>GoTest<cr>",       { desc = "Rodar testes" })
map("n", "<leader>gT",  "<cmd>GoTestFile<cr>",   { desc = "Testar arquivo" })
map("n", "<leader>gc",  "<cmd>GoCoverage<cr>",   { desc = "Coverage" })
map("n", "<leader>gi",  "<cmd>GoImports<cr>",    { desc = "Organizar imports" })
map("n", "<leader>ge",  "<cmd>GoIfErr<cr>",      { desc = "if err != nil" })
map("n", "<leader>gfs", "<cmd>GoFillStruct<cr>", { desc = "Preencher struct" })
map("n", "<leader>gat", "<cmd>GoAddTag<cr>",     { desc = "Adicionar tags" })
map("n", "<leader>gar", "<cmd>GoAlt!<cr>",       { desc = "Alternar test/impl" })

-- ─── Diagnósticos ─────────────────────────────────────────────────────────────
map("n", "[d",          vim.diagnostic.goto_prev,  { desc = "Diagnóstico anterior" })
map("n", "]d",          vim.diagnostic.goto_next,  { desc = "Próximo diagnóstico" })
map("n", "<leader>dl",  vim.diagnostic.open_float, { desc = "Detalhe diagnóstico" })

-- ─── Debug (DAP) ──────────────────────────────────────────────────────────────
map("n", "<F5>",  function() require("dap").continue() end,          { desc = "DAP: Continuar" })
map("n", "<F10>", function() require("dap").step_over() end,         { desc = "DAP: Step over" })
map("n", "<F11>", function() require("dap").step_into() end,         { desc = "DAP: Step into" })
map("n", "<F12>", function() require("dap").step_out() end,          { desc = "DAP: Step out" })
map("n", "<leader>db", function() require("dap").toggle_breakpoint() end, { desc = "Breakpoint" })
map("n", "<leader>du", function() require("dapui").toggle() end,     { desc = "DAP UI" })
map("n", "<leader>dt", function() require("dap-go").debug_test() end, { desc = "Debug test Go" })

-- ─── Testes (Neotest) ─────────────────────────────────────────────────────────
map("n", "<leader>tn", function() require("neotest").run.run() end,               { desc = "Test: próximo" })
map("n", "<leader>tf", function() require("neotest").run.run(vim.fn.expand("%")) end, { desc = "Test: arquivo" })
map("n", "<leader>ts", function() require("neotest").summary.toggle() end,        { desc = "Test: summary" })
map("n", "<leader>to", function() require("neotest").output_panel.toggle() end,   { desc = "Test: output" })

-- ─── Terminal ─────────────────────────────────────────────────────────────────
map("n", "<leader>tt", "<cmd>ToggleTerm<cr>", { desc = "Terminal" })
map("t", "<Esc><Esc>", "<C-\\><C-n>",         { desc = "Sair terminal" })

-- ─── Git ──────────────────────────────────────────────────────────────────────
map("n", "<leader>gg", "<cmd>LazyGit<cr>", { desc = "LazyGit" })

-- ─── Trouble ──────────────────────────────────────────────────────────────────
map("n", "<leader>xx", "<cmd>TroubleToggle<cr>",                           { desc = "Trouble" })
map("n", "<leader>xw", "<cmd>TroubleToggle workspace_diagnostics<cr>",    { desc = "Workspace diag" })
`
}

func contentLazy() string {
	return `-- lua/config/lazy.lua

-- Bootstrap do lazy.nvim (Windows safe)
local lazypath = vim.fn.stdpath("data") .. "\\lazy\\lazy.nvim"
if not vim.uv.fs_stat(lazypath) then
  vim.fn.system({
    "git", "clone",
    "--filter=blob:none",
    "https://github.com/folke/lazy.nvim.git",
    "--branch=stable",
    lazypath,
  })
end
vim.opt.rtp:prepend(lazypath)

require("lazy").setup({
  { import = "plugins.ui" },
  { import = "plugins.telescope" },
  { import = "plugins.treesitter" },
  { import = "plugins.lsp" },
  { import = "plugins.completion" },
  { import = "plugins.go" },
  { import = "plugins.extras" },
}, {
  defaults  = { lazy = true },
  install   = { colorscheme = { "catppuccin" } },
  checker   = { enabled = true, notify = false },
  -- Windows: desabilitar plugins legados
  performance = {
    rtp = {
      disabled_plugins = {
        "gzip", "tarPlugin", "tohtml", "tutor", "zipPlugin",
      },
    },
  },
})
`
}

func contentUI() string {
	return `-- lua/plugins/ui.lua
return {
  -- Tema
  {
    "catppuccin/nvim",
    name = "catppuccin",
    priority = 1000,
    lazy = false,
    opts = {
      flavour = "mocha",
      integrations = {
        cmp = true, gitsigns = true, nvimtree = true,
        telescope = { enabled = true }, treesitter = true, which_key = true,
      },
    },
    config = function(_, opts)
      require("catppuccin").setup(opts)
      vim.cmd.colorscheme("catppuccin")
    end,
  },

  -- Statusline
  {
    "nvim-lualine/lualine.nvim",
    event = "VeryLazy",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    opts = {
      options = {
        theme = "catppuccin-nvim",
        component_separators = { left = "", right = "" },
        section_separators   = { left = "", right = "" },
        globalstatus = true,
      },
      sections = {
        lualine_a = { "mode" },
        lualine_b = { "branch", "diff", "diagnostics" },
        lualine_c = { { "filename", path = 1 } },
        lualine_x = {
          {
            function()
              local clients = vim.lsp.get_clients({ bufnr = 0 })
              if #clients == 0 then return "" end
              return " " .. table.concat(vim.tbl_map(function(c) return c.name end, clients), ", ")
            end,
          },
          "encoding", "fileformat", "filetype",
        },
        lualine_y = { "progress" },
        lualine_z = { "location" },
      },
    },
  },

  -- Bufferline
  {
    "akinsho/bufferline.nvim",
    event = "VeryLazy",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    opts = {
      options = {
        diagnostics    = "nvim_lsp",
        separator_style = "slant",
      },
    },
  },

  -- File Tree
  {
    "nvim-tree/nvim-tree.lua",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    keys = { { "<leader>e", desc = "File Tree" } },
    opts = {
      filters  = { dotfiles = false },
      git      = { enable = true },
      renderer = { highlight_git = true, icons = { show = { git = true } } },
      -- Windows: seguir symlinks
      filesystem_watchers = { enable = true },
    },
  },

  -- Indent guides
  {
    "lukas-reineke/indent-blankline.nvim",
    event = { "BufReadPost", "BufNewFile" },
    main = "ibl",
    opts = { indent = { char = "│" }, scope = { enabled = true } },
  },

  -- Git signs
  {
    "lewis6991/gitsigns.nvim",
    event = { "BufReadPost", "BufNewFile" },
    opts = {
      signs = {
        add          = { text = "▎" },
        change       = { text = "▎" },
        delete       = { text = "" },
        topdelete    = { text = "" },
        changedelete = { text = "▎" },
      },
    },
  },

  -- Notificações
  {
    "rcarriga/nvim-notify",
    lazy = false,
    opts = { timeout = 3000, render = "compact", stages = "fade" },
    config = function(_, opts)
      require("notify").setup(opts)
      vim.notify = require("notify")
    end,
  },

  -- Which-key
  { "folke/which-key.nvim", event = "VeryLazy", opts = {} },

  -- Trouble
  {
    "folke/trouble.nvim",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    keys = {
      { "<leader>xx", "<cmd>TroubleToggle<cr>", desc = "Trouble" },
      { "<leader>xw", "<cmd>TroubleToggle workspace_diagnostics<cr>", desc = "Workspace" },
    },
    opts = {},
  },

  -- Todo comments
  {
    "folke/todo-comments.nvim",
    event = { "BufReadPost", "BufNewFile" },
    dependencies = { "nvim-lua/plenary.nvim" },
    opts = {},
    keys = { { "<leader>ft", "<cmd>TodoTelescope<cr>", desc = "TODOs" } },
  },
}
`
}

func contentTelescope() string {
	return `-- lua/plugins/telescope.lua
return {
  {
    "nvim-telescope/telescope.nvim",
    cmd = "Telescope",
    dependencies = {
      "nvim-lua/plenary.nvim",
      -- Windows: usa telescope-fzf-native com cmake (não make)
      {
        "nvim-telescope/telescope-fzf-native.nvim",
        build = "cmake -S. -Bbuild -DCMAKE_BUILD_TYPE=Release && cmake --build build --config Release",
        cond = function()
          return vim.fn.executable("cmake") == 1
        end,
      },
      "nvim-telescope/telescope-ui-select.nvim",
    },
    config = function()
      local telescope = require("telescope")
      local actions   = require("telescope.actions")

      telescope.setup({
        defaults = {
          prompt_prefix   = "  ",
          selection_caret = " ",
          path_display    = { "truncate" },
          sorting_strategy = "ascending",
          layout_config = {
            horizontal = { prompt_position = "top", preview_width = 0.55 },
            width = 0.87, height = 0.80,
          },
          mappings = {
            i = {
              ["<C-j>"] = actions.move_selection_next,
              ["<C-k>"] = actions.move_selection_previous,
              ["<C-q>"] = actions.send_selected_to_qflist + actions.open_qflist,
              ["<Esc>"] = actions.close,
            },
          },
        },
        extensions = {
          fzf = {
            fuzzy = true,
            override_generic_sorter = true,
            override_file_sorter = true,
            case_mode = "smart_case",
          },
          ["ui-select"] = { require("telescope.themes").get_dropdown() },
        },
      })

      pcall(telescope.load_extension, "fzf")
      telescope.load_extension("ui-select")
    end,
  },
}
`
}

func contentTreesitter() string {
	return `-- lua/plugins/treesitter.lua
return {
  {
    "nvim-treesitter/nvim-treesitter",
    event = { "BufReadPost", "BufNewFile" },
    build = ":TSUpdate",
    dependencies = {
      "nvim-treesitter/nvim-treesitter-textobjects",
      "nvim-treesitter/nvim-treesitter-context",
    },
    config = function()
      require("nvim-treesitter.configs").setup({
        ensure_installed = {
          "go", "gomod", "gosum", "gowork",
          "lua", "vim", "vimdoc",
          "json", "yaml", "toml",
          "markdown", "markdown_inline",
          "bash", "dockerfile", "sql",
        },
        highlight = { enable = true },
        indent    = { enable = true },
        textobjects = {
          select = {
            enable    = true,
            lookahead = true,
            keymaps   = {
              ["af"] = "@function.outer",
              ["if"] = "@function.inner",
              ["ac"] = "@class.outer",
              ["ic"] = "@class.inner",
              ["aa"] = "@parameter.outer",
              ["ia"] = "@parameter.inner",
            },
          },
          move = {
            enable     = true,
            set_jumps  = true,
            goto_next_start     = { ["]f"] = "@function.outer", ["]c"] = "@class.outer" },
            goto_previous_start = { ["[f"] = "@function.outer", ["[c"] = "@class.outer" },
          },
        },
      })

      require("treesitter-context").setup({ enable = true, max_lines = 3 })
    end,
  },
}
`
}

func contentLSP() string {
	return `-- lua/plugins/lsp.lua
return {
  -- Mason: gerencia LSPs no Windows sem precisar instalar manualmente
  {
    "williamboman/mason.nvim",
    cmd   = "Mason",
    build = ":MasonUpdate",
    opts  = {
      ui = {
        border = "rounded",
        icons  = { package_installed = "✓", package_pending = "➜", package_uninstalled = "✗" },
      },
      -- Garante que PATH do Windows seja respeitado
      PATH = "prepend",
    },
  },

  {
    "williamboman/mason-lspconfig.nvim",
    dependencies = { "williamboman/mason.nvim" },
    opts = {
      ensure_installed = {
        "gopls", "golangci_lint_ls",
        "lua_ls", "jsonls", "yamlls", "dockerls", "bashls",
      },
      automatic_installation = true,
    },
  },

  {
    "neovim/nvim-lspconfig",
    event = { "BufReadPre", "BufNewFile" },
    dependencies = {
      "williamboman/mason.nvim",
      "williamboman/mason-lspconfig.nvim",
      "hrsh7th/cmp-nvim-lsp",
    },
    config = function()
      local lspconfig    = require("lspconfig")
      local capabilities = require("cmp_nvim_lsp").default_capabilities()

      vim.diagnostic.config({
        virtual_text = { prefix = "●", source = "if_many" },
        signs        = true,
        underline    = true,
        update_in_insert = false,
        severity_sort    = true,
        float = { border = "rounded", source = "always" },
      })

      local signs = { Error = " ", Warn = " ", Hint = "󰠠 ", Info = " " }
      for type, icon in pairs(signs) do
        local hl = "DiagnosticSign" .. type
        vim.fn.sign_define(hl, { text = icon, texthl = hl, numhl = "" })
      end

      local on_attach = function(client, bufnr)
        local map = function(keys, func, desc)
          vim.keymap.set("n", keys, func, { buffer = bufnr, desc = "LSP: " .. desc })
        end
        map("gd",         require("telescope.builtin").lsp_definitions,    "Definição")
        map("gD",         vim.lsp.buf.declaration,                          "Declaração")
        map("gr",         require("telescope.builtin").lsp_references,     "Referências")
        map("gi",         require("telescope.builtin").lsp_implementations, "Implementações")
        map("gt",         require("telescope.builtin").lsp_type_definitions,"Tipo")
        map("K",          vim.lsp.buf.hover,                                "Hover")
        map("<C-k>",      vim.lsp.buf.signature_help,                       "Signature")
        map("<leader>rn", vim.lsp.buf.rename,                               "Renomear")
        map("<leader>ca", vim.lsp.buf.code_action,                          "Code action")
      end

      -- gopls
      lspconfig.gopls.setup({
        capabilities = capabilities,
        on_attach    = on_attach,
        settings = {
          gopls = {
            analyses = {
              unusedparams  = true, shadow = true,
              unusedwrite   = true, nilness = true,
              fieldalignment = true,
            },
            hints = {
              assignVariableTypes    = true,
              compositeLiteralFields = true,
              compositeLiteralTypes  = true,
              constantValues         = true,
              functionTypeParameters = true,
              parameterNames         = true,
              rangeVariableTypes     = true,
            },
            staticcheck         = true,
            gofumpt             = true,
            usePlaceholders     = true,
            completeUnimported  = true,
            codelenses = {
              gc_details          = true,
              generate            = true,
              run_govulncheck     = true,
              tidy                = true,
              upgrade_dependency  = true,
            },
          },
        },
      })

      lspconfig.golangci_lint_ls.setup({ capabilities = capabilities, on_attach = on_attach })
      lspconfig.lua_ls.setup({
        capabilities = capabilities,
        on_attach    = on_attach,
        settings = {
          Lua = {
            runtime     = { version = "LuaJIT" },
            diagnostics = { globals = { "vim" } },
            workspace   = { checkThirdParty = false, library = vim.api.nvim_get_runtime_file("", true) },
            telemetry   = { enable = false },
          },
        },
      })

      for _, server in ipairs({ "jsonls", "yamlls", "dockerls", "bashls" }) do
        lspconfig[server].setup({ capabilities = capabilities, on_attach = on_attach })
      end
    end,
  },
}
`
}

func contentCompletion() string {
	return `-- lua/plugins/completion.lua
return {
  {
    "hrsh7th/nvim-cmp",
    event = "InsertEnter",
    dependencies = {
      "hrsh7th/cmp-nvim-lsp",
      "hrsh7th/cmp-buffer",
      "hrsh7th/cmp-path",
      "hrsh7th/cmp-nvim-lua",
      "saadparwaiz1/cmp_luasnip",
      {
        "L3MON4D3/LuaSnip",
        -- Windows: build com cmake se disponível, senão skip
        build = vim.fn.has("win32") == 1 and "" or "make install_jsregexp",
        dependencies = { "rafamadriz/friendly-snippets" },
        config = function()
          require("luasnip.loaders.from_vscode").lazy_load()
          local ls = require("luasnip")
          local s, t, i = ls.snippet, ls.text_node, ls.insert_node

          ls.add_snippets("go", {
            s("ife", { t("if err != nil {"), t({ "", "\treturn " }), i(1, "err"), t({ "", "}" }) }),
            s("fm",  { t("func main() {"), t({ "", "\t" }), i(1), t({ "", "}" }) }),
            s("lp",  { t('log.Printf("'), i(1, "msg"), t('", '), i(2), t(")") }),
            s("fe",  { t('fmt.Errorf("'), i(1, "msg"), t(': %w", '), i(2, "err"), t(")") }),
          })
        end,
      },
      "onsails/lspkind.nvim",
    },
    config = function()
      local cmp     = require("cmp")
      local luasnip = require("luasnip")
      local lspkind = require("lspkind")

      cmp.setup({
        snippet = { expand = function(args) luasnip.lsp_expand(args.body) end },
        window  = {
          completion    = cmp.config.window.bordered(),
          documentation = cmp.config.window.bordered(),
        },
        mapping = cmp.mapping.preset.insert({
          ["<C-b>"]     = cmp.mapping.scroll_docs(-4),
          ["<C-f>"]     = cmp.mapping.scroll_docs(4),
          ["<C-Space>"] = cmp.mapping.complete(),
          ["<C-e>"]     = cmp.mapping.abort(),
          ["<CR>"]      = cmp.mapping.confirm({ behavior = cmp.ConfirmBehavior.Replace, select = false }),
          ["<Tab>"] = cmp.mapping(function(fallback)
            if cmp.visible() then cmp.select_next_item()
            elseif luasnip.expand_or_jumpable() then luasnip.expand_or_jump()
            else fallback() end
          end, { "i", "s" }),
          ["<S-Tab>"] = cmp.mapping(function(fallback)
            if cmp.visible() then cmp.select_prev_item()
            elseif luasnip.jumpable(-1) then luasnip.jump(-1)
            else fallback() end
          end, { "i", "s" }),
        }),
        sources = cmp.config.sources({
          { name = "nvim_lsp", priority = 1000 },
          { name = "luasnip",  priority = 750 },
          { name = "nvim_lua", priority = 500 },
          { name = "buffer",   priority = 250, keyword_length = 3 },
          { name = "path",     priority = 200 },
        }),
        formatting = {
          format = lspkind.cmp_format({
            mode = "symbol_text", maxwidth = 50, ellipsis_char = "...",
            menu = { nvim_lsp = "[LSP]", luasnip = "[Snip]", buffer = "[Buf]", path = "[Path]" },
          }),
        },
        experimental = { ghost_text = true },
      })
    end,
  },
  { "hrsh7th/cmp-cmdline", event = "CmdlineEnter" },
}
`
}

func contentGo() string {
	return `-- lua/plugins/go.lua
return {
  -- go.nvim
  {
    "ray-x/go.nvim",
    dependencies = { "ray-x/guihua.lua", "neovim/nvim-lspconfig", "nvim-treesitter/nvim-treesitter" },
    ft    = { "go", "gomod", "gowork", "gotmpl" },
    build = ':lua require("go.install").update_all_sync()',
    config = function()
      require("go").setup({
        gofmt        = "gofumpt",
        max_line_len = 120,
        lsp_cfg      = false,
        lsp_gofumpt  = true,
        lsp_on_attach = false,
        test_runner  = "go",
        run_in_floaterm = true,
        -- Windows: usar pwsh para comandos
        go = "go",
        dap_debug        = true,
        dap_debug_keymap = false,
        diagnostic = {
          hdlr        = true,
          underline   = true,
          virtual_text = { space = 4, prefix = "●" },
          signs       = true,
          update_in_insert = false,
        },
      })

      local go_group = vim.api.nvim_create_augroup("GoGroup", { clear = true })

      vim.api.nvim_create_autocmd("BufWritePre", {
        group   = go_group,
        pattern = "*.go",
        callback = function()
          require("go.format").goimports()
        end,
      })

      vim.api.nvim_create_autocmd("CursorHold", {
        group   = go_group,
        pattern = "*.go",
        callback = function()
          vim.diagnostic.open_float(nil, { focus = false, scope = "cursor" })
        end,
      })
    end,
  },

  -- conform.nvim
  {
    "stevearc/conform.nvim",
    event = { "BufWritePre" },
    cmd   = { "ConformInfo" },
    config = function()
      require("conform").setup({
        formatters_by_ft = {
          go   = { "goimports", "gofumpt" },
          lua  = { "stylua" },
          json = { "prettier" },
          yaml = { "prettier" },
        },
        format_on_save = { timeout_ms = 3000, lsp_fallback = true },
      })
    end,
  },

  -- nvim-dap + delve
  {
    "mfussenegger/nvim-dap",
    dependencies = {
      {
        "leoluz/nvim-dap-go",
        ft = "go",
        config = function()
          require("dap-go").setup({
            delve = {
              path              = "dlv",
              initialize_timeout_sec = 20,
              port              = "${port}",
              -- Windows: necessário para o delve funcionar
              build_flags       = "",
            },
          })
        end,
      },
      {
        "rcarriga/nvim-dap-ui",
        dependencies = { "nvim-neotest/nvim-nio" },
        config = function()
          local dap, dapui = require("dap"), require("dapui")
          dapui.setup()
          dap.listeners.after.event_initialized["dapui_config"]  = dapui.open
          dap.listeners.before.event_terminated["dapui_config"]  = dapui.close
          dap.listeners.before.event_exited["dapui_config"]      = dapui.close
        end,
      },
    },
    keys = {
      { "<leader>db", function() require("dap").toggle_breakpoint() end, desc = "Breakpoint" },
      { "<leader>du", function() require("dapui").toggle() end,          desc = "DAP UI" },
      { "<leader>dt", function() require("dap-go").debug_test() end,     desc = "Debug test" },
    },
  },

  -- neotest
  {
    "nvim-neotest/neotest",
    dependencies = {
      "nvim-neotest/nvim-nio",
      "nvim-lua/plenary.nvim",
      "nvim-treesitter/nvim-treesitter",
      "antoinemadec/FixCursorHold.nvim",
      "nvim-neotest/neotest-go",
    },
    ft = "go",
    config = function()
      require("neotest").setup({
        adapters = {
          require("neotest-go")({
            args = { "-count=1", "-timeout=60s", "-race", "-cover" },
          }),
        },
        output = { open_on_run = true },
      })
    end,
  },
}
`
}

func contentExtras() string {
	return `-- lua/plugins/extras.lua
return {
  -- Autopairs
  {
    "windwp/nvim-autopairs",
    event = "InsertEnter",
    opts  = { check_ts = true },
    config = function(_, opts)
      local autopairs = require("nvim-autopairs")
      autopairs.setup(opts)
      local cmp_autopairs = require("nvim-autopairs.completion.cmp")
      require("cmp").event:on("confirm_done", cmp_autopairs.on_confirm_done())
    end,
  },

  -- Comentários
  {
    "numToStr/Comment.nvim",
    event = { "BufReadPost", "BufNewFile" },
    opts  = {},
  },

  -- Surround
  { "kylechui/nvim-surround", event = "VeryLazy", opts = {} },

  -- Terminal (Windows: abre PowerShell por padrão)
  {
    "akinsho/toggleterm.nvim",
    version = "*",
    keys    = { "<leader>tt" },
    opts = {
      open_mapping = [[<leader>tt]],
      direction    = "float",
      float_opts   = { border = "curved" },
      -- Windows: usar pwsh
      shell = vim.fn.has("win32") == 1 and "pwsh" or vim.o.shell,
    },
  },

  -- LazyGit
  {
    "kdheepak/lazygit.nvim",
    dependencies = { "nvim-lua/plenary.nvim" },
    keys = { { "<leader>gg", "<cmd>LazyGit<cr>", desc = "LazyGit" } },
  },

  -- Illuminate
  {
    "RRethy/vim-illuminate",
    event = { "BufReadPost", "BufNewFile" },
    opts  = { delay = 200, providers = { "lsp", "treesitter" } },
    config = function(_, opts) require("illuminate").configure(opts) end,
  },



  -- Noice (UI melhorado)
  {
    "folke/noice.nvim",
    event = "VeryLazy",
    dependencies = { "MunifTanjim/nui.nvim", "rcarriga/nvim-notify" },
    opts = {
      lsp = {
        override = {
          ["vim.lsp.util.convert_input_to_markdown_lines"] = true,
          ["vim.lsp.util.stylize_markdown"]                = true,
          ["cmp.entry.get_documentation"]                  = true,
        },
      },
      routes = {
        { filter = { event = "msg_show", kind = "", find = "written" }, opts = { skip = true } },
      },
      presets = { bottom_search = true, command_palette = true, long_message_to_split = true },
    },
  },

  -- Dependências base
  { "nvim-lua/plenary.nvim",        lazy = true },
  { "nvim-tree/nvim-web-devicons",  lazy = true },
}
`
}

// ─── Pós-instalação ───────────────────────────────────────────────────────────

func printNextSteps() {
	header("Próximos Passos")

	steps := []string{
		"1. Instale uma Nerd Font: https://www.nerdfonts.com",
		"   Configure-a no seu terminal (Windows Terminal recomendado)",
		"",
		"2. Instale CMake (para telescope-fzf-native):",
		"   winget install Kitware.CMake",
		"",
		"3. Instale make (para alguns plugins):",
		"   winget install GnuWin32.Make",
		"   OU: choco install make",
		"",
		"4. Abra o Neovim — lazy.nvim instalará tudo automaticamente:",
		"   nvim",
		"",
		"5. Dentro do Neovim, execute:",
		"   :MasonUpdate          ← instala/atualiza LSPs",
		"   :TSUpdate             ← atualiza parsers",
		"   :GoInstallBinaries    ← instala ferramentas Go extras",
		"",
		"6. Reinicie o Neovim. Pronto!",
	}

	for _, s := range steps {
		if s == "" {
			fmt.Println()
		} else if strings.HasPrefix(s, "   ") {
			fmt.Printf("  %s%s%s\n", colorCyan, s, colorReset)
		} else {
			fmt.Printf("  %s%s%s\n", colorWhite, s, colorReset)
		}
	}

	separator()
	fmt.Printf("\n  %s%sAtalhos principais:%s\n\n", colorBold, colorGreen, colorReset)
	shortcuts := [][2]string{
		{"<Space>ff",  "Buscar arquivos"},
		{"<Space>fg",  "Grep no projeto"},
		{"<Space>e",   "File tree"},
		{"<Space>gg",  "LazyGit"},
		{"gd",         "Ir para definição"},
		{"K",          "Hover docs"},
		{"<Space>gt",  "Rodar testes Go"},
		{"<Space>dt",  "Debug test atual"},
		{"<F5>",       "Iniciar/continuar debug"},
	}
	for _, s := range shortcuts {
		fmt.Printf("  %s%-18s%s %s\n", colorYellow, s[0], colorReset, s[1])
	}
	fmt.Println()
}

// ─── Main ─────────────────────────────────────────────────────────────────────

func main() {
	if runtime.GOOS != "windows" {
		fmt.Printf("%s\nAVISO: Este installer foi feito para Windows.%s\n", colorYellow, colorReset)
		fmt.Printf("Para Linux/macOS, a config Neovim ainda é gerada corretamente.\n\n")
	}

	// Banner
	fmt.Printf("\n%s%s", colorBold, colorBlue)
	fmt.Println("  ███╗   ██╗███████╗ ██████╗ ██╗   ██╗██╗███╗   ███╗")
	fmt.Println("  ████╗  ██║██╔════╝██╔═══██╗██║   ██║██║████╗ ████║")
	fmt.Println("  ██╔██╗ ██║█████╗  ██║   ██║██║   ██║██║██╔████╔██║")
	fmt.Println("  ██║╚██╗██║██╔══╝  ██║   ██║╚██╗ ██╔╝██║██║╚██╔╝██║")
	fmt.Println("  ██║ ╚████║███████╗╚██████╔╝ ╚████╔╝ ██║██║ ╚═╝ ██║")
	fmt.Println("  ╚═╝  ╚═══╝╚══════╝ ╚═════╝   ╚═══╝  ╚═╝╚═╝     ╚═╝")
	fmt.Printf("%s", colorReset)
	fmt.Printf("  %sGo Dev Environment Installer para Windows%s\n\n", colorCyan, colorReset)

	// Parse args
	args := os.Args[1:]
	skipChecks   := contains(args, "--skip-checks")
	skipGoTools  := contains(args, "--skip-go-tools")
	installDeps  := contains(args, "--install-deps")
	onlyConfig   := contains(args, "--only-config")
	doctorMode   := contains(args, "--doctor")

	if contains(args, "--help") || contains(args, "-h") {
		printHelp()
		return
	}

	if doctorMode {
		ok := checkRequirements()
		if !ok {
			os.Exit(1)
		}
		return
	}

	// Instalar dependências via winget (opcional)
	if installDeps && !onlyConfig {
		installDependenciesWinget()
	}

	// Verificar pré-requisitos
	if !skipChecks && !onlyConfig {
		ok := checkRequirements()
		if !ok {
			fmt.Printf("\n%s  Alguns pré-requisitos estão faltando.%s\n", colorYellow, colorReset)
			fmt.Printf("  Use %s--install-deps%s para tentar instalar via winget.\n", colorCyan, colorReset)
			fmt.Printf("  Ou instale manualmente e rode novamente.\n")
			fmt.Printf("  Para continuar mesmo assim: %s--skip-checks%s\n\n", colorCyan, colorReset)
			os.Exit(1)
		}
	}

	// Instalar Go tools
	if !skipGoTools && !onlyConfig {
		if commandExists("go") {
			installGoTools()
		} else {
			warn("Go não encontrado — pulando instalação de Go tools")
		}
	}

	// Gerar configs do Neovim
	generateConfigs()

	// Próximos passos
	printNextSteps()

	fmt.Printf("  %s%s🎉 Instalação concluída!%s\n\n", colorBold, colorGreen, colorReset)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func printHelp() {
	fmt.Printf("\n%sUso:%s nvim-go-installer [opções]\n\n", colorBold, colorReset)
	fmt.Printf("%sOpções:%s\n", colorBold, colorReset)
	options := [][2]string{
		{"--install-deps",   "Instala dependências via winget (Neovim, ripgrep, fd, git)"},
		{"--skip-checks",    "Pula verificação de pré-requisitos"},
		{"--skip-go-tools",  "Pula instalação das Go tools"},
		{"--only-config",    "Apenas gera os arquivos de config (sem instalar nada)"},
		{"--doctor",         "Executa diagnóstico do ambiente e conectividade"},
		{"--help, -h",       "Mostra esta ajuda"},
	}
	for _, opt := range options {
		fmt.Printf("  %s%-20s%s %s\n", colorCyan, opt[0], colorReset, opt[1])
	}
	fmt.Printf("\n%sExemplos:%s\n", colorBold, colorReset)
	fmt.Printf("  %s# Instalação completa (recomendado)%s\n", colorGreen, colorReset)
	fmt.Printf("  nvim-go-installer.exe --install-deps\n\n")
	fmt.Printf("  %s# Apenas gerar configs (já tem tudo instalado)%s\n", colorGreen, colorReset)
	fmt.Printf("  nvim-go-installer.exe --only-config\n\n")
	fmt.Printf("  %s# Pular verificações%s\n", colorGreen, colorReset)
	fmt.Printf("  nvim-go-installer.exe --skip-checks\n\n")
}
