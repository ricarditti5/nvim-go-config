package main

import (
	"encoding/json"
	"fmt"
	"io"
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

func header(msg string) {
	fmt.Printf("\n%s%s╔══════════════════════════════════════════════════════╗%s\n", colorBold, colorBlue, colorReset)
	fmt.Printf("%s%s║ %-52s║%s\n", colorBold, colorBlue, "  "+msg, colorReset)
	fmt.Printf("%s%s╚══════════════════════════════════════════════════════╝%s\n\n", colorBold, colorBlue, colorReset)
}
func step(msg string)    { fmt.Printf("%s%s  ➜%s  %s\n", colorBold, colorCyan, colorReset, msg) }
func success(msg string) { fmt.Printf("%s  ✓%s  %s\n", colorGreen, colorReset, msg) }
func warn(msg string)    { fmt.Printf("%s  ⚠%s  %s\n", colorYellow, colorReset, msg) }
func fail(msg string)    { fmt.Printf("%s  ✗%s  %s\n", colorRed, colorReset, msg) }
func info(msg string)    { fmt.Printf("%s  ℹ%s  %s\n", colorPurple, colorReset, msg) }
func separator() {
	fmt.Printf("%s  ──────────────────────────────────────────────────────%s\n", colorBlue, colorReset)
}

func commandExists(cmd string) bool { _, err := exec.LookPath(cmd); return err == nil }

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func runCommandSilent(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func getVersion(cmd string, args ...string) string {
	out, err := runCommandSilent(cmd, args...)
	if err != nil {
		return ""
	}
	if lines := strings.Split(out, "\n"); len(lines) > 0 {
		s := strings.TrimSpace(lines[0])
		if len(s) > 42 {
			return s[:42] + "..."
		}
		return s
	}
	return out
}

func nvimConfigDir() string {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Local")
		}
		return filepath.Join(base, "nvim")
	}
	// Linux / macOS: $XDG_CONFIG_HOME/nvim ou ~/.config/nvim
	xdg := os.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(xdg, "nvim")
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// ─── Definição de linguagens ──────────────────────────────────────────────────

// Language representa uma linguagem suportada com os seus LSPs, formatters e
// ferramentas de desenvolvimento específicas.
type Language struct {
	ID          string   // identificador interno (ex: "go", "python")
	Name        string   // nome display
	MasonLSPs   []string // servidores LSP a instalar via Mason
	Formatters  []string // formatters (conform.nvim)
	Linters     []string // linters (via Mason ou npm)
	Extensions  []string // extensões de ficheiro (.go, .py, ...)
	TSParsers   []string // parsers do Treesitter
	ExtraPlugin string   // plugin extra específico (ex: "ray-x/go.nvim")
	GoTools     []GoTool // ferramentas Go (só para Go)
	NodeTools   []string // pacotes npm globais
	PipTools    []string // pacotes pip
	Notes       string   // nota de instalação manual
}

type GoTool struct{ Name, Package string }

// allLanguages define todas as linguagens disponíveis
var allLanguages = map[string]Language{
	"go": {
		ID:   "go",
		Name: "Go",
		MasonLSPs: []string{
			"gopls",
			"golangci_lint_ls",
		},
		Formatters:  []string{"goimports", "gofumpt"},
		Linters:     []string{"golangci-lint"},
		Extensions:  []string{".go", ".gomod", ".gosum"},
		TSParsers:   []string{"go", "gomod", "gosum", "gowork"},
		ExtraPlugin: "go.nvim",
		GoTools: []GoTool{
			{"gopls (LSP)", "golang.org/x/tools/gopls@latest"},
			{"gofumpt", "mvdan.cc/gofumpt@latest"},
			{"goimports", "golang.org/x/tools/cmd/goimports@latest"},
			{"delve (debugger)", "github.com/go-delve/delve/cmd/dlv@latest"},
			{"golangci-lint", "github.com/golangci/golangci-lint/cmd/golangci-lint@latest"},
			{"gomodifytags", "github.com/fatih/gomodifytags@latest"},
			{"gotests", "github.com/cweill/gotests/gotests@latest"},
			{"govulncheck", "golang.org/x/vuln/cmd/govulncheck@latest"},
			{"impl", "github.com/josharian/impl@latest"},
		},
	},
	"python": {
		ID:   "python",
		Name: "Python",
		MasonLSPs: []string{
			"pyright",
			"ruff_lsp",
		},
		Formatters: []string{"black", "isort", "ruff"},
		Linters:    []string{"ruff", "mypy"},
		Extensions: []string{".py", ".pyw", ".pyi"},
		TSParsers:  []string{"python"},
		PipTools:   []string{"black", "isort", "ruff", "mypy", "debugpy"},
		Notes:      "Requer Python 3.8+ no PATH",
	},
	"typescript": {
		ID:   "typescript",
		Name: "TypeScript / JavaScript",
		MasonLSPs: []string{
			"ts_ls",
			"eslint",
			"tailwindcss",
		},
		Formatters: []string{"prettier", "eslint_d"},
		Linters:    []string{"eslint"},
		Extensions: []string{".ts", ".tsx", ".js", ".jsx", ".mjs"},
		TSParsers:  []string{"typescript", "javascript", "tsx", "jsx"},
		NodeTools:  []string{"typescript", "prettier", "eslint", "@biomejs/biome"},
		Notes:      "Requer Node.js 18+ no PATH",
	},
	"rust": {
		ID:   "rust",
		Name: "Rust",
		MasonLSPs: []string{
			"rust_analyzer",
		},
		Formatters: []string{"rustfmt"},
		Linters:    []string{"clippy"},
		Extensions: []string{".rs"},
		TSParsers:  []string{"rust"},
		Notes:      "Instala rust-analyzer via Mason. rustfmt e clippy via `rustup component add`",
	},
	"cpp": {
		ID:   "cpp",
		Name: "C / C++",
		MasonLSPs: []string{
			"clangd",
			"cmake",
		},
		Formatters: []string{"clang-format"},
		Linters:    []string{"cpplint"},
		Extensions: []string{".c", ".cpp", ".cc", ".h", ".hpp"},
		TSParsers:  []string{"c", "cpp", "cmake"},
		Notes:      "Requer clang/LLVM instalado no sistema",
	},
	"java": {
		ID:   "java",
		Name: "Java / Kotlin",
		MasonLSPs: []string{
			"jdtls",
			"kotlin_language_server",
		},
		Formatters: []string{"google-java-format"},
		Extensions: []string{".java", ".kt", ".kts"},
		TSParsers:  []string{"java", "kotlin"},
		Notes:      "Requer JDK 17+ no PATH. jdtls é pesado — a primeira abertura demora.",
	},
	"csharp": {
		ID:   "csharp",
		Name: "C# / .NET",
		MasonLSPs: []string{
			"omnisharp",
		},
		Formatters: []string{"csharpier"},
		Extensions: []string{".cs", ".csproj", ".sln"},
		TSParsers:  []string{"c_sharp"},
		Notes:      "Requer .NET SDK 6+ no PATH",
	},
	"lua": {
		ID:   "lua",
		Name: "Lua",
		MasonLSPs: []string{
			"lua_ls",
		},
		Formatters: []string{"stylua"},
		Extensions: []string{".lua"},
		TSParsers:  []string{"lua"},
	},
}

// allLanguageIDs retorna todos os IDs ordenados
func allLanguageIDs() []string {
	ids := make([]string, 0, len(allLanguages))
	for id := range allLanguages {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// ─── Sistema de Perfis ────────────────────────────────────────────────────────

// ProfileMeta descreve um perfil guardado.
type ProfileMeta struct {
	Name      string   `json:"name"`
	Languages []string `json:"languages"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// ProfilesConfig é o conteúdo de profiles.json.
type ProfilesConfig struct {
	ActiveProfile string        `json:"active_profile"`
	Profiles      []ProfileMeta `json:"profiles"`
}

// profilesDir devolve o diretório raiz dos perfis.
func profilesDir() string {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Local")
		}
		return filepath.Join(base, "nvim-profiles")
	}
	xdg := os.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(xdg, "nvim-profiles")
}

// profilesJSON devolve o caminho do ficheiro de metadados.
func profilesJSON() string {
	return filepath.Join(profilesDir(), "profiles.json")
}

// loadProfilesConfig lê profiles.json. Devolve config vazia se não existir.
func loadProfilesConfig() ProfilesConfig {
	data, err := os.ReadFile(profilesJSON())
	if err != nil {
		return ProfilesConfig{}
	}
	var cfg ProfilesConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		warn("profiles.json corrompido — a começar do zero")
		return ProfilesConfig{}
	}
	return cfg
}

// saveProfilesConfig escreve profiles.json.
func saveProfilesConfig(cfg ProfilesConfig) {
	if err := os.MkdirAll(profilesDir(), 0755); err != nil {
		warn(fmt.Sprintf("Não foi possível criar diretório de perfis: %v", err))
		return
	}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(profilesJSON(), data, 0644); err != nil {
		warn(fmt.Sprintf("Não foi possível guardar profiles.json: %v", err))
	}
}

// generateProfileName gera o nome automático a partir dos IDs de linguagem.
// Ex: ["go","python"] → "go_python"
func generateProfileName(langs []Language) string {
	ids := make([]string, 0, len(langs))
	for _, l := range langs {
		if l.ID != "lua" { // lua é sempre incluída, não faz parte do nome
			ids = append(ids, l.ID)
		}
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return "default"
	}
	return strings.Join(ids, "_")
}

// copyDir copia recursivamente src → dst.
func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// saveCurrentAsProfile guarda a config nvim ativa no perfil indicado.
func saveCurrentAsProfile(profileName string) {
	configDir := nvimConfigDir()
	if _, err := os.Stat(configDir); err != nil {
		return // nada para guardar
	}
	dest := filepath.Join(profilesDir(), profileName)
	_ = os.RemoveAll(dest)
	if err := copyDir(configDir, dest); err != nil {
		warn(fmt.Sprintf("Não foi possível guardar perfil %q: %v", profileName, err))
	} else {
		success(fmt.Sprintf("Perfil %q guardado", profileName))
	}
}

// activateProfile copia um perfil guardado para o nvim config dir.
func activateProfile(profileName string) bool {
	src := filepath.Join(profilesDir(), profileName)
	if _, err := os.Stat(src); err != nil {
		fail(fmt.Sprintf("Perfil %q não encontrado", profileName))
		return false
	}
	configDir := nvimConfigDir()
	// Guardar config atual como perfil ativo antes de sobrescrever
	cfg := loadProfilesConfig()
	if cfg.ActiveProfile != "" && cfg.ActiveProfile != profileName {
		step(fmt.Sprintf("Guardando perfil atual (%q) antes de trocar…", cfg.ActiveProfile))
		saveCurrentAsProfile(cfg.ActiveProfile)
	}
	_ = os.RemoveAll(configDir)
	if err := copyDir(src, configDir); err != nil {
		fail(fmt.Sprintf("Erro ao ativar perfil %q: %v", profileName, err))
		return false
	}
	cfg.ActiveProfile = profileName
	// Atualizar UpdatedAt
	for i, p := range cfg.Profiles {
		if p.Name == profileName {
			cfg.Profiles[i].UpdatedAt = time.Now().Format(time.RFC3339)
		}
	}
	saveProfilesConfig(cfg)
	success(fmt.Sprintf("Perfil %q%s ativo!", colorCyan+profileName+colorReset, ""))
	return true
}

// registerProfile regista ou atualiza metadados de um perfil em profiles.json.
func registerProfile(cfg *ProfilesConfig, name string, langs []Language) {
	langIDs := make([]string, 0, len(langs))
	for _, l := range langs {
		if l.ID != "lua" {
			langIDs = append(langIDs, l.ID)
		}
	}
	now := time.Now().Format(time.RFC3339)
	for i, p := range cfg.Profiles {
		if p.Name == name {
			cfg.Profiles[i].Languages = langIDs
			cfg.Profiles[i].UpdatedAt = now
			return
		}
	}
	cfg.Profiles = append(cfg.Profiles, ProfileMeta{
		Name:      name,
		Languages: langIDs,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

// listProfiles imprime todos os perfis guardados.
func listProfiles() {
	header("Perfis Guardados")
	cfg := loadProfilesConfig()
	if len(cfg.Profiles) == 0 {
		info("Nenhum perfil encontrado. Execute o installer para criar o primeiro.")
		return
	}
	fmt.Printf("  %s%-20s %-30s %-12s%s\n", colorBold, "NOME", "LINGUAGENS", "ATUALIZADO", colorReset)
	separator()
	for _, p := range cfg.Profiles {
		active := "  "
		if p.Name == cfg.ActiveProfile {
			active = colorGreen + "▶ " + colorReset
		}
		updated := p.UpdatedAt
		if len(updated) > 10 {
			updated = updated[:10]
		}
		fmt.Printf("  %s%s%-20s%s %-30s %s\n",
			active,
			colorCyan, p.Name, colorReset,
			strings.Join(p.Languages, ", "),
			updated,
		)
	}
	fmt.Printf("\n  %s▶ = perfil ativo%s\n", colorGreen, colorReset)
}

// deleteProfile remove um perfil guardado.
func deleteProfile(name string) {
	cfg := loadProfilesConfig()
	if name == cfg.ActiveProfile {
		warn(fmt.Sprintf("Perfil %q está ativo — desativa primeiro com --switch=<outro>", name))
		return
	}
	path := filepath.Join(profilesDir(), name)
	if err := os.RemoveAll(path); err != nil {
		fail(fmt.Sprintf("Erro ao apagar perfil %q: %v", name, err))
		return
	}
	newProfiles := cfg.Profiles[:0]
	for _, p := range cfg.Profiles {
		if p.Name != name {
			newProfiles = append(newProfiles, p)
		}
	}
	cfg.Profiles = newProfiles
	saveProfilesConfig(cfg)
	success(fmt.Sprintf("Perfil %q apagado", name))
}

// ─── Seleção interativa de linguagens ─────────────────────────────────────────

func selectLanguages(flags []string) []Language {
	// Flags explícitas: --lang=go,python,...
	for _, f := range flags {
		if strings.HasPrefix(f, "--lang=") {
			raw := strings.TrimPrefix(f, "--lang=")
			ids := strings.Split(raw, ",")
			return resolveLanguages(ids)
		}
	}
	// --all-langs ou --all: todas as linguagens de uma vez
	if contains(flags, "--all-langs") || contains(flags, "--all") {
		return resolveLanguages(allLanguageIDs())
	}

	// Modo interativo
	fmt.Printf("\n%s%s  Linguagens disponíveis:%s\n\n", colorBold, colorCyan, colorReset)
	ids := allLanguageIDs()
	for i, id := range ids {
		lang := allLanguages[id]
		fmt.Printf("  %s%d)%s  %-18s %s%s%s\n",
			colorYellow, i+1, colorReset,
			lang.Name,
			colorPurple, strings.Join(lang.MasonLSPs, ", "), colorReset,
		)
	}
	fmt.Printf("\n  %sExemplo: 1 3 5  |  go,python  |  all (todas)%s\n\n", colorCyan, colorReset)
	fmt.Printf("  %sSeleção (Enter para só Go):%s ", colorBold, colorReset)

	var input string
	fmt.Scanln(&input)
	input = strings.TrimSpace(input)

	if input == "" {
		input = "go"
	}
	// "all" no modo interativo também funciona
	if input == "all" {
		return resolveLanguages(allLanguageIDs())
	}

	// Tentar por números
	parts := strings.Fields(input)
	var selectedIDs []string
	for _, p := range parts {
		// Número?
		num := 0
		for _, c := range p {
			if c >= '0' && c <= '9' {
				num = num*10 + int(c-'0')
			} else {
				num = -1
				break
			}
		}
		if num >= 1 && num <= len(ids) {
			selectedIDs = append(selectedIDs, ids[num-1])
			continue
		}
		// Separado por vírgula ou nome direto
		for _, sub := range strings.Split(p, ",") {
			sub = strings.TrimSpace(sub)
			if sub != "" {
				selectedIDs = append(selectedIDs, sub)
			}
		}
	}

	if len(selectedIDs) == 0 {
		selectedIDs = []string{"go"}
	}
	return resolveLanguages(selectedIDs)
}

func resolveLanguages(ids []string) []Language {
	var result []Language
	seen := map[string]bool{}
	// lua é sempre incluído (config do próprio Neovim)
	for _, id := range append([]string{"lua"}, ids...) {
		id = strings.ToLower(strings.TrimSpace(id))
		if seen[id] {
			continue
		}
		if lang, ok := allLanguages[id]; ok {
			result = append(result, lang)
			seen[id] = true
		} else {
			warn(fmt.Sprintf("Linguagem desconhecida: %q (ignorada)", id))
		}
	}
	return result
}

// ─── Verificação de pré-requisitos ────────────────────────────────────────────

type Requirement struct {
	Name, Cmd, Install string
	VersionArgs        []string
}

func checkRequirements(langs []Language) bool {
	header("Verificando Pré-requisitos")

	base := []Requirement{
		{"Neovim >= 0.10", "nvim", "winget install Neovim.Neovim", []string{"--version"}},
		{"Git", "git", "winget install Git.Git", []string{"--version"}},
		{"ripgrep (rg)", "rg", "winget install BurntSushi.ripgrep.MSVC", []string{"--version"}},
		{"fd", "fd", "winget install sharkdp.fd", []string{"--version"}},
		{"make", "make", "winget install GnuWin32.Make", []string{"--version"}},
	}

	// Adicionar requisitos por linguagem
	langReqs := map[string]Requirement{
		"go":         {"Go >= 1.21", "go", "winget install GoLang.Go", []string{"version"}},
		"python":     {"Python 3.8+", "python", "winget install Python.Python.3", []string{"--version"}},
		"typescript": {"Node.js 18+", "node", "winget install OpenJS.NodeJS.LTS", []string{"--version"}},
		"rust":       {"Rust / cargo", "cargo", "https://rustup.rs", []string{"--version"}},
		"cpp":        {"clang / clangd", "clang", "winget install LLVM.LLVM", []string{"--version"}},
		"java":       {"Java JDK 17+", "java", "winget install Microsoft.OpenJDK.17", []string{"-version"}},
		"csharp":     {".NET SDK 6+", "dotnet", "winget install Microsoft.DotNet.SDK.8", []string{"--version"}},
	}

	seen := map[string]bool{}
	for _, lang := range langs {
		if req, ok := langReqs[lang.ID]; ok && !seen[lang.ID] {
			base = append(base, req)
			seen[lang.ID] = true
		}
	}

	allOk := true
	for _, req := range base {
		if commandExists(req.Cmd) {
			ver := getVersion(req.Cmd, req.VersionArgs...)
			success(fmt.Sprintf("%-22s %s%s%s", req.Name, colorCyan, ver, colorReset))
		} else {
			fail(fmt.Sprintf("%-22s NÃO ENCONTRADO", req.Name))
			info(fmt.Sprintf("  Instalar: %s%s%s", colorYellow, req.Install, colorReset))
			allOk = false
		}
	}
	return allOk
}

// ─── Instalação de ferramentas específicas ────────────────────────────────────

func installLangTools(langs []Language) {
	for _, lang := range langs {
		// Go tools
		if len(lang.GoTools) > 0 && commandExists("go") {
			header(fmt.Sprintf("Go tools — %s", lang.Name))
			for _, t := range lang.GoTools {
				step(t.Name)
				if err := runCommand("go", "install", t.Package); err != nil {
					warn(fmt.Sprintf("Falha: %v", err))
				} else {
					success(t.Name)
				}
			}
		}
		// Node tools
		if len(lang.NodeTools) > 0 && commandExists("npm") {
			header(fmt.Sprintf("npm tools — %s", lang.Name))
			args := append([]string{"install", "-g"}, lang.NodeTools...)
			step("npm install -g " + strings.Join(lang.NodeTools, " "))
			if err := runCommand("npm", args...); err != nil {
				warn(fmt.Sprintf("Falha: %v", err))
			} else {
				success(strings.Join(lang.NodeTools, ", "))
			}
		}
		// Pip tools
		if len(lang.PipTools) > 0 && commandExists("pip") {
			header(fmt.Sprintf("pip tools — %s", lang.Name))
			args := append([]string{"install", "--upgrade"}, lang.PipTools...)
			step("pip install " + strings.Join(lang.PipTools, " "))
			if err := runCommand("pip", args...); err != nil {
				warn(fmt.Sprintf("Falha: %v", err))
			} else {
				success(strings.Join(lang.PipTools, ", "))
			}
		}
		// Notas manuais
		if lang.Notes != "" {
			info(fmt.Sprintf("%s: %s", lang.Name, lang.Notes))
		}
	}
}

// ─── Geração de configs Neovim ────────────────────────────────────────────────

func generateConfigs(langs []Language, profileName string) {
	header("Gerando Configuração do Neovim")

	configDir := nvimConfigDir()
	step(fmt.Sprintf("Config dir: %s%s%s", colorCyan, configDir, colorReset))

	// ── Sistema de perfis ──────────────────────────────────────────────────────
	cfg := loadProfilesConfig()

	// 1. Guardar a config ativa atual no seu perfil antes de sobrescrever
	if cfg.ActiveProfile != "" {
		step(fmt.Sprintf("Guardando perfil atual (%s%s%s) antes de gerar novo…", colorCyan, cfg.ActiveProfile, colorReset))
		saveCurrentAsProfile(cfg.ActiveProfile)
	} else if _, err := os.Stat(configDir); err == nil {
		// Config existente sem perfil → backup com timestamp como fallback
		backup := configDir + ".bak_" + time.Now().Format("20060102_150405")
		warn(fmt.Sprintf("Config sem perfil registado — backup de segurança em: %s", backup))
		if err := copyDir(configDir, backup); err != nil {
			warn(fmt.Sprintf("Backup não pôde ser criado: %v", err))
		} else {
			success("Backup de segurança feito")
		}
	}

	// ── Calcular conjuntos de LSPs, parsers, etc. ──────────────────────────────
	var (
		masonLSPs        []string
		formatters       = map[string][]string{}
		tsLangs          []string
		extraPluginFiles []string
	)

	// Base: sempre incluído
	masonLSPs = append(masonLSPs, "jsonls", "yamlls", "dockerls", "bashls")
	tsLangs = append(tsLangs, "json", "yaml", "toml", "markdown", "markdown_inline", "bash", "dockerfile", "sql", "vim", "vimdoc")

	seenLSP := map[string]bool{"jsonls": true, "yamlls": true, "dockerls": true, "bashls": true}
	seenTS := map[string]bool{}
	for _, t := range tsLangs {
		seenTS[t] = true
	}

	for _, lang := range langs {
		for _, lsp := range lang.MasonLSPs {
			if !seenLSP[lsp] {
				masonLSPs = append(masonLSPs, lsp)
				seenLSP[lsp] = true
			}
		}
		for _, ts := range lang.TSParsers {
			if !seenTS[ts] {
				tsLangs = append(tsLangs, ts)
				seenTS[ts] = true
			}
		}
		if len(lang.Formatters) > 0 {
			for _, ext := range lang.Extensions {
				formatters[ext] = lang.Formatters
			}
		}
		if lang.ExtraPlugin != "" {
			extraPluginFiles = append(extraPluginFiles, lang.ExtraPlugin)
		}
	}

	// Verificar se Go está entre as linguagens para incluir go.nvim
	hasGo := false
	hasPython := false
	hasTS := false
	hasRust := false
	for _, l := range langs {
		switch l.ID {
		case "go":
			hasGo = true
		case "python":
			hasPython = true
		case "typescript":
			hasTS = true
		case "rust":
			hasRust = true
		}
	}

	files := map[string]string{
		"init.lua":                   genInitLua(),
		"lua/config/options.lua":     genOptions(),
		"lua/config/keymaps.lua":     genKeymaps(hasGo),
		"lua/config/lazy.lua":        genLazy(hasGo, hasPython, hasTS, hasRust),
		"lua/plugins/ui.lua":         genUI(),
		"lua/plugins/telescope.lua":  genTelescope(),
		"lua/plugins/treesitter.lua": genTreesitter(tsLangs),
		"lua/plugins/lsp.lua":        genLSP(masonLSPs),
		"lua/plugins/completion.lua": genCompletion(hasGo),
		"lua/plugins/extras.lua":     genExtras(),
		"lua/plugins/lang/go.lua":    genGoPlugin(),
	}

	// Plugins por linguagem
	if hasPython {
		files["lua/plugins/lang/python.lua"] = genPythonPlugin()
	}
	if hasTS {
		files["lua/plugins/lang/typescript.lua"] = genTSPlugin()
	}
	if hasRust {
		files["lua/plugins/lang/rust.lua"] = genRustPlugin()
	}

	// Conform formatters dinâmicos
	files["lua/plugins/conform.lua"] = genConform(langs)

	_ = extraPluginFiles // usado acima para detecção

	paths := make([]string, 0, len(files))
	for k := range files {
		paths = append(paths, k)
	}
	sort.Strings(paths)

	for _, rel := range paths {
		full := filepath.Join(configDir, filepath.FromSlash(rel))
		if err := writeFile(full, files[rel]); err != nil {
			fail(fmt.Sprintf("Erro ao criar %s: %v", rel, err))
		} else {
			success(rel)
		}
	}

	// ── Guardar no perfil e atualizar metadata ─────────────────────────────────
	separator()
	step(fmt.Sprintf("Guardando perfil %s%q%s…", colorCyan, profileName, colorReset))
	saveCurrentAsProfile(profileName)
	registerProfile(&cfg, profileName, langs)
	cfg.ActiveProfile = profileName
	saveProfilesConfig(cfg)
	success(fmt.Sprintf("Perfil %s%q%s registado e ativo", colorCyan, profileName, colorReset))
	info(fmt.Sprintf("Diretório de perfis: %s", profilesDir()))
}

// ─── Instalação de deps via winget ────────────────────────────────────────────

func installDepsWinget() {
	header("Instalando Dependências via winget")
	pkgs := []struct{ Name, ID, Cmd string }{
		{"Neovim", "Neovim.Neovim", "nvim"},
		{"ripgrep", "BurntSushi.ripgrep.MSVC", "rg"},
		{"fd", "sharkdp.fd", "fd"},
		{"Git", "Git.Git", "git"},
	}
	for _, pkg := range pkgs {
		if commandExists(pkg.Cmd) {
			info(fmt.Sprintf("%-12s já instalado", pkg.Name))
			continue
		}
		step(fmt.Sprintf("Instalando %s...", pkg.Name))
		if err := runCommand("winget", "install", "--id", pkg.ID, "-e", "--silent"); err != nil {
			warn(fmt.Sprintf("Falha: %v", err))
		} else {
			success(pkg.Name)
		}
	}
}

// ─── Conteúdo dos ficheiros Lua ───────────────────────────────────────────────

func genInitLua() string {
	return `-- init.lua  (Windows: %LOCALAPPDATA%\nvim\init.lua | Linux/Mac: ~/.config/nvim/init.lua)
require("config.options")
require("config.keymaps")
require("config.lazy")
`
}

func genOptions() string {
	return `-- lua/config/options.lua
local opt = vim.opt

opt.number         = true
opt.relativenumber = true
opt.cursorline     = true
opt.signcolumn     = "yes"
opt.scrolloff      = 8
opt.sidescrolloff  = 8

-- Indentação padrão (LSPs ajustam por linguagem via editorconfig)
opt.tabstop        = 4
opt.shiftwidth     = 4
opt.softtabstop    = 4
opt.expandtab      = true  -- a maioria das linguagens usa spaces; Go sobrescreve via ftplugin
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

-- Clipboard
opt.clipboard = "unnamedplus"

-- Undo persistente
opt.undofile = true
opt.undodir  = vim.fn.stdpath("data") .. (vim.fn.has("win32") == 1 and "\\undo" or "/undo")

-- Encoding
opt.fileencoding = "utf-8"
opt.fileformats  = "unix,dos"

-- Folding (treesitter)
opt.foldmethod = "expr"
opt.foldexpr   = "nvim_treesitter#foldexpr()"
opt.foldenable = false
opt.foldlevel  = 99

-- Shell (Windows → PowerShell)
if vim.fn.has("win32") == 1 then
  opt.shell         = "pwsh"
  opt.shellcmdflag  = "-NoLogo -NoProfile -ExecutionPolicy RemoteSigned -Command"
  opt.shellquote    = ""
  opt.shellxquote   = ""
  opt.shellpipe     = "| Out-File -Encoding UTF8 %s"
  opt.shellredir    = "| Out-File -Encoding UTF8 %s"
end

-- Go: tabs reais (sobrescreve o expandtab acima para .go)
vim.api.nvim_create_autocmd("FileType", {
  pattern = "go",
  callback = function()
    vim.opt_local.expandtab = false
    vim.opt_local.tabstop   = 4
    vim.opt_local.shiftwidth = 4
  end,
})
`
}

func genKeymaps(hasGo bool) string {
	goMaps := ""
	if hasGo {
		goMaps = `
-- ─── Go específico ────────────────────────────────────────────────────────────
map("n", "<leader>gt",  "<cmd>GoTest<cr>",       { desc = "Go: Rodar testes" })
map("n", "<leader>gT",  "<cmd>GoTestFile<cr>",   { desc = "Go: Testar arquivo" })
map("n", "<leader>gc",  "<cmd>GoCoverage<cr>",   { desc = "Go: Coverage" })
map("n", "<leader>gi",  "<cmd>GoImports<cr>",    { desc = "Go: Imports" })
map("n", "<leader>ge",  "<cmd>GoIfErr<cr>",      { desc = "Go: if err != nil" })
map("n", "<leader>gfs", "<cmd>GoFillStruct<cr>", { desc = "Go: Preencher struct" })
map("n", "<leader>gat", "<cmd>GoAddTag<cr>",     { desc = "Go: Tags struct" })
map("n", "<leader>gar", "<cmd>GoAlt!<cr>",       { desc = "Go: Alternar impl/test" })
`
	}

	return `-- lua/config/keymaps.lua
local map = vim.keymap.set

vim.g.mapleader      = " "
vim.g.maplocalleader = " "

-- ─── Geral ────────────────────────────────────────────────────────────────────
map("n", "<leader>w",  "<cmd>w<cr>",   { desc = "Salvar" })
map("n", "<leader>q",  "<cmd>q<cr>",   { desc = "Fechar" })
map("n", "<leader>Q",  "<cmd>qa!<cr>", { desc = "Fechar tudo" })
map("n", "<Esc>",      "<cmd>nohlsearch<cr>" )
map({ "n", "i", "v" }, "<C-s>", "<cmd>w<cr>",   { desc = "Salvar" })
map({ "n", "i", "v" }, "<C-q>", "<cmd>q<cr>",   { desc = "Fechar" })

-- Mover linhas
map("v", "J", ":m '>+1<CR>gv=gv")
map("v", "K", ":m '<-2<CR>gv=gv")

-- Scroll centrado
map("n", "<C-d>", "<C-d>zz")
map("n", "<C-u>", "<C-u>zz")
map("n", "n", "nzzzv")
map("n", "N", "Nzzzv")

-- Splits
map("n", "<leader>sv", "<cmd>vsplit<cr>")
map("n", "<leader>sh", "<cmd>split<cr>")
map("n", "<C-h>", "<C-w>h")
map("n", "<C-l>", "<C-w>l")
map("n", "<C-j>", "<C-w>j")
map("n", "<C-k>", "<C-w>k")

-- Buffers
map("n", "<S-l>", "<cmd>bnext<cr>")
map("n", "<S-h>", "<cmd>bprevious<cr>")
map("n", "<leader>bd", "<cmd>bdelete<cr>", { desc = "Fechar buffer" })

-- ─── Telescope ────────────────────────────────────────────────────────────────
map("n", "<leader>ff", "<cmd>Telescope find_files<cr>",           { desc = "Buscar arquivos" })
map("n", "<leader>fg", "<cmd>Telescope live_grep<cr>",            { desc = "Grep projeto" })
map("n", "<leader>fb", "<cmd>Telescope buffers<cr>",              { desc = "Buffers" })
map("n", "<leader>fr", "<cmd>Telescope oldfiles<cr>",             { desc = "Recentes" })
map("n", "<leader>fs", "<cmd>Telescope lsp_document_symbols<cr>", { desc = "Símbolos" })
map("n", "<leader>ft", "<cmd>TodoTelescope<cr>",                  { desc = "TODOs" })

-- ─── File Tree ────────────────────────────────────────────────────────────────
map("n", "<leader>e", "<cmd>NvimTreeToggle<cr>",   { desc = "File tree" })
map("n", "<leader>E", "<cmd>NvimTreeFindFile<cr>", { desc = "Revelar arquivo" })

-- ─── LSP ──────────────────────────────────────────────────────────────────────
map("n", "<leader>la", "<cmd>lua vim.lsp.buf.code_action()<cr>",            { desc = "Code actions" })
map("n", "<leader>lr", "<cmd>lua vim.lsp.buf.rename()<cr>",                 { desc = "Renomear" })
map("n", "<leader>lf", "<cmd>lua require('conform').format({async=true})<cr>", { desc = "Formatar" })
map("n", "<leader>ld", "<cmd>Telescope diagnostics<cr>",                    { desc = "Diagnósticos" })
map("n", "<leader>li", "<cmd>LspInfo<cr>",                                  { desc = "LSP Info" })

-- ─── Diagnósticos ─────────────────────────────────────────────────────────────
map("n", "[d",         vim.diagnostic.goto_prev,  { desc = "Diag anterior" })
map("n", "]d",         vim.diagnostic.goto_next,  { desc = "Próximo diag" })
map("n", "<leader>dl", vim.diagnostic.open_float, { desc = "Detalhe diag" })

-- ─── Debug (DAP) ──────────────────────────────────────────────────────────────
map("n", "<F5>",       function() require("dap").continue() end,          { desc = "DAP: Continuar" })
map("n", "<F10>",      function() require("dap").step_over() end,         { desc = "DAP: Step over" })
map("n", "<F11>",      function() require("dap").step_into() end,         { desc = "DAP: Step into" })
map("n", "<F12>",      function() require("dap").step_out() end,          { desc = "DAP: Step out" })
map("n", "<leader>db", function() require("dap").toggle_breakpoint() end, { desc = "Breakpoint" })
map("n", "<leader>du", function() require("dapui").toggle() end,          { desc = "DAP UI" })

-- ─── Testes (Neotest) ─────────────────────────────────────────────────────────
map("n", "<leader>tn", function() require("neotest").run.run() end,               { desc = "Test: próximo" })
map("n", "<leader>tf", function() require("neotest").run.run(vim.fn.expand("%")) end, { desc = "Test: arquivo" })
map("n", "<leader>ts", function() require("neotest").summary.toggle() end,        { desc = "Test: summary" })
map("n", "<leader>to", function() require("neotest").output_panel.toggle() end,   { desc = "Test: output" })

-- ─── Utilitários ──────────────────────────────────────────────────────────────
map("n", "<leader>gg", "<cmd>LazyGit<cr>",       { desc = "LazyGit" })
map("n", "<leader>tt", "<cmd>ToggleTerm<cr>",    { desc = "Terminal" })
map("t", "<Esc><Esc>", "<C-\\><C-n>")
map("n", "<leader>xx", "<cmd>TroubleToggle<cr>", { desc = "Trouble" })
map("n", "<leader>xw", "<cmd>TroubleToggle workspace_diagnostics<cr>", { desc = "Workspace diag" })
` + goMaps
}

func genLazy(hasGo, hasPython, hasTS, hasRust bool) string {
	langImports := ""
	if hasGo {
		langImports += `  { import = "plugins.lang.go" },` + "\n"
	}
	if hasPython {
		langImports += `  { import = "plugins.lang.python" },` + "\n"
	}
	if hasTS {
		langImports += `  { import = "plugins.lang.typescript" },` + "\n"
	}
	if hasRust {
		langImports += `  { import = "plugins.lang.rust" },` + "\n"
	}

	return `-- lua/config/lazy.lua
local lazypath = vim.fn.stdpath("data") .. (vim.fn.has("win32") == 1 and "\\lazy\\lazy.nvim" or "/lazy/lazy.nvim")
if not vim.uv.fs_stat(lazypath) then
  vim.fn.system({ "git", "clone", "--filter=blob:none",
    "https://github.com/folke/lazy.nvim.git", "--branch=stable", lazypath })
end
vim.opt.rtp:prepend(lazypath)

require("lazy").setup({
  { import = "plugins.ui" },
  { import = "plugins.telescope" },
  { import = "plugins.treesitter" },
  { import = "plugins.lsp" },
  { import = "plugins.completion" },
  { import = "plugins.conform" },
  { import = "plugins.extras" },
` + langImports + `}, {
  defaults  = { lazy = true },
  install   = { colorscheme = { "catppuccin" } },
  checker   = { enabled = true, notify = false },
  performance = {
    rtp = { disabled_plugins = { "gzip", "tarPlugin", "tohtml", "tutor", "zipPlugin" } },
  },
})
`
}

func genUI() string {
	return `-- lua/plugins/ui.lua
return {
  { "catppuccin/nvim", name = "catppuccin", priority = 1000, lazy = false,
    opts = {
      flavour = "mocha",
      integrations = { cmp = true, gitsigns = true, nvimtree = true,
        telescope = { enabled = true }, treesitter = true, which_key = true },
    },
    config = function(_, opts) require("catppuccin").setup(opts); vim.cmd.colorscheme("catppuccin") end,
  },
  { "nvim-lualine/lualine.nvim", event = "VeryLazy",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    opts = {
      options = { theme = "catppuccin-nvim", globalstatus = true,
        component_separators = { left = "", right = "" },
        section_separators   = { left = "", right = "" } },
      sections = {
        lualine_a = { "mode" },
        lualine_b = { "branch", "diff", "diagnostics" },
        lualine_c = { { "filename", path = 1 } },
        lualine_x = {
          { function()
              local clients = vim.lsp.get_clients({ bufnr = 0 })
              if #clients == 0 then return "" end
              return " " .. table.concat(vim.tbl_map(function(c) return c.name end, clients), ", ")
            end },
          "encoding", "fileformat", "filetype",
        },
        lualine_y = { "progress" },
        lualine_z = { "location" },
      },
    },
  },
  { "akinsho/bufferline.nvim", event = "VeryLazy",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    opts = { options = { diagnostics = "nvim_lsp", separator_style = "slant" } },
  },
  { "nvim-tree/nvim-tree.lua", dependencies = { "nvim-tree/nvim-web-devicons" },
    keys = { { "<leader>e" } },
    opts = { filters = { dotfiles = false }, git = { enable = true },
      renderer = { highlight_git = true, icons = { show = { git = true } } },
      filesystem_watchers = { enable = true } },
  },
  { "lukas-reineke/indent-blankline.nvim", event = { "BufReadPost", "BufNewFile" },
    main = "ibl", opts = { indent = { char = "│" }, scope = { enabled = true } } },
  { "lewis6991/gitsigns.nvim", event = { "BufReadPost", "BufNewFile" },
    opts = { signs = { add = { text = "▎" }, change = { text = "▎" },
      delete = { text = "" }, topdelete = { text = "" }, changedelete = { text = "▎" } } } },
  { "rcarriga/nvim-notify", lazy = false,
    opts = { timeout = 3000, render = "compact", stages = "fade" },
    config = function(_, opts) require("notify").setup(opts); vim.notify = require("notify") end },
  { "folke/which-key.nvim", event = "VeryLazy", opts = {} },
  { "folke/trouble.nvim", dependencies = { "nvim-tree/nvim-web-devicons" },
    keys = {
      { "<leader>xx", "<cmd>TroubleToggle<cr>" },
      { "<leader>xw", "<cmd>TroubleToggle workspace_diagnostics<cr>" },
    }, opts = {} },
  { "folke/todo-comments.nvim", event = { "BufReadPost", "BufNewFile" },
    dependencies = { "nvim-lua/plenary.nvim" }, opts = {} },
  { "folke/noice.nvim", event = "VeryLazy",
    dependencies = { "MunifTanjim/nui.nvim", "rcarriga/nvim-notify" },
    opts = {
      lsp = { override = {
        ["vim.lsp.util.convert_input_to_markdown_lines"] = true,
        ["vim.lsp.util.stylize_markdown"] = true,
        ["cmp.entry.get_documentation"] = true,
      } },
      routes = { { filter = { event = "msg_show", kind = "", find = "written" }, opts = { skip = true } } },
      presets = { bottom_search = true, command_palette = true, long_message_to_split = true },
    } },
  { "nvim-lua/plenary.nvim", lazy = true },
  { "nvim-tree/nvim-web-devicons", lazy = true },
}
`
}

func genTelescope() string {
	return `-- lua/plugins/telescope.lua
return {
  { "nvim-telescope/telescope.nvim", cmd = "Telescope",
    dependencies = {
      "nvim-lua/plenary.nvim",
      { "nvim-telescope/telescope-fzf-native.nvim",
        build = vim.fn.has("win32") == 1
          and "cmake -S. -Bbuild -DCMAKE_BUILD_TYPE=Release && cmake --build build --config Release"
          or "make",
        cond = function()
          return vim.fn.executable(vim.fn.has("win32") == 1 and "cmake" or "make") == 1
        end },
      "nvim-telescope/telescope-ui-select.nvim",
    },
    config = function()
      local telescope = require("telescope")
      local actions   = require("telescope.actions")
      telescope.setup({
        defaults = {
          prompt_prefix = "  ", selection_caret = " ",
          path_display = { "truncate" }, sorting_strategy = "ascending",
          layout_config = { horizontal = { prompt_position = "top", preview_width = 0.55 },
            width = 0.87, height = 0.80 },
          mappings = { i = {
            ["<C-j>"] = actions.move_selection_next,
            ["<C-k>"] = actions.move_selection_previous,
            ["<C-q>"] = actions.send_selected_to_qflist + actions.open_qflist,
            ["<Esc>"] = actions.close,
          } },
        },
        extensions = {
          fzf = { fuzzy = true, override_generic_sorter = true, override_file_sorter = true, case_mode = "smart_case" },
          ["ui-select"] = { require("telescope.themes").get_dropdown() },
        },
      })
      pcall(telescope.load_extension, "fzf")
      telescope.load_extension("ui-select")
    end },
}
`
}

func genTreesitter(parsers []string) string {
	quoted := make([]string, len(parsers))
	for i, p := range parsers {
		quoted[i] = fmt.Sprintf(`        "%s"`, p)
	}
	list := strings.Join(quoted, ",\n")
	return `-- lua/plugins/treesitter.lua
return {
  { "nvim-treesitter/nvim-treesitter", event = { "BufReadPost", "BufNewFile" }, build = ":TSUpdate",
    dependencies = { "nvim-treesitter/nvim-treesitter-textobjects", "nvim-treesitter/nvim-treesitter-context" },
    config = function()
      require("nvim-treesitter.configs").setup({
        ensure_installed = {
` + list + `
        },
        highlight = { enable = true },
        indent    = { enable = true },
        textobjects = {
          select = {
            enable = true, lookahead = true,
            keymaps = {
              ["af"] = "@function.outer", ["if"] = "@function.inner",
              ["ac"] = "@class.outer",    ["ic"] = "@class.inner",
              ["aa"] = "@parameter.outer",["ia"] = "@parameter.inner",
            },
          },
          move = {
            enable = true, set_jumps = true,
            goto_next_start     = { ["]f"] = "@function.outer", ["]c"] = "@class.outer" },
            goto_previous_start = { ["[f"] = "@function.outer", ["[c"] = "@class.outer" },
          },
        },
      })
      require("treesitter-context").setup({ enable = true, max_lines = 3 })
    end },
}
`
}

func genLSP(lsps []string) string {
	quoted := make([]string, len(lsps))
	for i, l := range lsps {
		quoted[i] = fmt.Sprintf(`        "%s"`, l)
	}
	list := strings.Join(quoted, ",\n")

	return `-- lua/plugins/lsp.lua
-- O Mason instala e gere todos os LSPs automaticamente.
-- Para adicionar um novo LSP: adicione o nome em ensure_installed e,
-- se precisar de config especial, adicione em lspconfig_setup abaixo.
return {
  { "williamboman/mason.nvim", cmd = "Mason", build = ":MasonUpdate",
    opts = { ui = { border = "rounded",
      icons = { package_installed = "✓", package_pending = "➜", package_uninstalled = "✗" } },
      PATH = "prepend" } },

  { "williamboman/mason-lspconfig.nvim", dependencies = { "williamboman/mason.nvim" },
    opts = {
      ensure_installed = {
` + list + `
      },
      automatic_installation = true,
    } },

  { "neovim/nvim-lspconfig", event = { "BufReadPre", "BufNewFile" },
    dependencies = { "williamboman/mason.nvim", "williamboman/mason-lspconfig.nvim", "hrsh7th/cmp-nvim-lsp" },
    config = function()
      local lspconfig    = require("lspconfig")
      local capabilities = require("cmp_nvim_lsp").default_capabilities()

      vim.diagnostic.config({
        virtual_text = { prefix = "●", source = "if_many" },
        signs = true, underline = true, update_in_insert = false,
        severity_sort = true, float = { border = "rounded", source = "always" },
      })
      local signs = { Error = " ", Warn = " ", Hint = "󰠠 ", Info = " " }
      for type, icon in pairs(signs) do
        vim.fn.sign_define("DiagnosticSign" .. type, { text = icon, texthl = "DiagnosticSign" .. type, numhl = "" })
      end

      -- on_attach: keymaps ativados quando LSP conecta ao buffer
      local on_attach = function(_, bufnr)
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

      -- Configuração específica por servidor
      local servers = {
        gopls = {
          settings = { gopls = {
            analyses   = { unusedparams = true, shadow = true, unusedwrite = true, nilness = true },
            hints      = { parameterNames = true, assignVariableTypes = true, rangeVariableTypes = true,
                           functionTypeParameters = true, compositeLiteralTypes = true, compositeLiteralFields = true },
            staticcheck = true, gofumpt = true, usePlaceholders = true, completeUnimported = true,
            codelenses  = { gc_details = true, generate = true, run_govulncheck = true, tidy = true, upgrade_dependency = true },
          } },
        },
        pyright = {
          settings = { python = { analysis = { typeCheckingMode = "standard", autoImportCompletions = true } } },
        },
        lua_ls = {
          settings = { Lua = {
            runtime = { version = "LuaJIT" },
            diagnostics = { globals = { "vim" } },
            workspace = { checkThirdParty = false, library = vim.api.nvim_get_runtime_file("", true) },
            telemetry = { enable = false },
          } },
        },
        rust_analyzer = {
          settings = { ["rust-analyzer"] = {
            checkOnSave = { command = "clippy" },
            cargo = { allFeatures = true },
            imports = { granularity = { group = "module" }, prefix = "self" },
          } },
        },
        ts_ls = {
          settings = { typescript = { inlayHints = {
            includeInlayParameterNameHints = "all",
            includeInlayFunctionParameterTypeHints = true,
            includeInlayVariableTypeHints = true,
          } } },
        },
      }

      -- Configuração default para servidores sem config especial
      local default_setup = function(server)
        lspconfig[server].setup({ capabilities = capabilities, on_attach = on_attach })
      end

      require("mason-lspconfig").setup_handlers({
        default_setup,  -- handler padrão para todos os servidores
        -- Handlers com config específica
        gopls = function()
          lspconfig.gopls.setup(vim.tbl_deep_extend("force",
            { capabilities = capabilities, on_attach = on_attach }, servers.gopls or {}))
        end,
        pyright = function()
          lspconfig.pyright.setup(vim.tbl_deep_extend("force",
            { capabilities = capabilities, on_attach = on_attach }, servers.pyright or {}))
        end,
        lua_ls = function()
          lspconfig.lua_ls.setup(vim.tbl_deep_extend("force",
            { capabilities = capabilities, on_attach = on_attach }, servers.lua_ls or {}))
        end,
        rust_analyzer = function()
          lspconfig.rust_analyzer.setup(vim.tbl_deep_extend("force",
            { capabilities = capabilities, on_attach = on_attach }, servers.rust_analyzer or {}))
        end,
        ts_ls = function()
          lspconfig.ts_ls.setup(vim.tbl_deep_extend("force",
            { capabilities = capabilities, on_attach = on_attach }, servers.ts_ls or {}))
        end,
      })
    end },
}
`
}

func genCompletion(hasGo bool) string {
	goSnippets := ""
	if hasGo {
		goSnippets = `
          ls.add_snippets("go", {
            s("ife", { t("if err != nil {"), t({ "", "\treturn " }), i(1, "err"), t({ "", "}" }) }),
            s("fm",  { t("func main() {"), t({ "", "\t" }), i(1), t({ "", "}" }) }),
            s("lp",  { t('log.Printf("'), i(1, "msg"), t('", '), i(2), t(")") }),
            s("fe",  { t('fmt.Errorf("'), i(1, "msg"), t(': %w", '), i(2, "err"), t(")") }),
          })`
	}

	return `-- lua/plugins/completion.lua
return {
  { "hrsh7th/nvim-cmp", event = "InsertEnter",
    dependencies = {
      "hrsh7th/cmp-nvim-lsp", "hrsh7th/cmp-buffer", "hrsh7th/cmp-path",
      "hrsh7th/cmp-nvim-lua", "saadparwaiz1/cmp_luasnip",
      { "L3MON4D3/LuaSnip",
        build = vim.fn.has("win32") == 1 and "" or "make install_jsregexp",
        dependencies = { "rafamadriz/friendly-snippets" },
        config = function()
          require("luasnip.loaders.from_vscode").lazy_load()
          local ls = require("luasnip")
          local s, t, i = ls.snippet, ls.text_node, ls.insert_node
          _ = s; _ = t; _ = i  -- silencia warnings` + goSnippets + `
        end },
      "onsails/lspkind.nvim",
    },
    config = function()
      local cmp     = require("cmp")
      local luasnip = require("luasnip")
      local lspkind = require("lspkind")
      cmp.setup({
        snippet = { expand = function(args) luasnip.lsp_expand(args.body) end },
        window  = { completion = cmp.config.window.bordered(), documentation = cmp.config.window.bordered() },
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
        formatting = { format = lspkind.cmp_format({
          mode = "symbol_text", maxwidth = 50, ellipsis_char = "...",
          menu = { nvim_lsp = "[LSP]", luasnip = "[Snip]", buffer = "[Buf]", path = "[Path]" },
        }) },
        experimental = { ghost_text = true },
      })
    end },
  { "hrsh7th/cmp-cmdline", event = "CmdlineEnter" },
}
`
}

func genConform(langs []Language) string {
	// Construir mapa ft -> formatters
	ftMap := map[string][]string{
		"lua":      {"stylua"},
		"json":     {"prettier"},
		"yaml":     {"prettier"},
		"markdown": {"prettier"},
		"sh":       {"shfmt"},
	}
	for _, lang := range langs {
		for _, ext := range lang.Extensions {
			// Mapear extensão para filetype
			ft := strings.TrimPrefix(ext, ".")
			ft = strings.ReplaceAll(ft, "tsx", "typescriptreact")
			ft = strings.ReplaceAll(ft, "jsx", "javascriptreact")
			ft = strings.ReplaceAll(ft, "ts", "typescript")
			ft = strings.ReplaceAll(ft, "js", "javascript")
			ft = strings.ReplaceAll(ft, "py", "python")
			ft = strings.ReplaceAll(ft, "pyw", "python")
			ft = strings.ReplaceAll(ft, "pyi", "python")
			ft = strings.ReplaceAll(ft, "rs", "rust")
			ft = strings.ReplaceAll(ft, "cs", "cs")
			if len(lang.Formatters) > 0 {
				ftMap[ft] = lang.Formatters
			}
		}
	}

	lines := ""
	fts := make([]string, 0, len(ftMap))
	for ft := range ftMap {
		fts = append(fts, ft)
	}
	sort.Strings(fts)
	for _, ft := range fts {
		fmts := ftMap[ft]
		quotedFmts := make([]string, len(fmts))
		for i, f := range fmts {
			quotedFmts[i] = fmt.Sprintf(`"%s"`, f)
		}
		lines += fmt.Sprintf("          %-20s = { %s },\n", ft, strings.Join(quotedFmts, ", "))
	}

	return `-- lua/plugins/conform.lua
-- Formatação automática ao salvar, por filetype.
-- Gerado automaticamente pelo installer com base nas linguagens selecionadas.
return {
  { "stevearc/conform.nvim", event = { "BufWritePre" }, cmd = { "ConformInfo" },
    config = function()
      require("conform").setup({
        formatters_by_ft = {
` + lines + `        },
        format_on_save = { timeout_ms = 3000, lsp_fallback = true },
      })
    end },
}
`
}

func genGoPlugin() string {
	return `-- lua/plugins/lang/go.lua
return {
  -- go.nvim: ferramentas avançadas para Go
  { "ray-x/go.nvim",
    dependencies = { "ray-x/guihua.lua", "neovim/nvim-lspconfig", "nvim-treesitter/nvim-treesitter" },
    ft    = { "go", "gomod", "gowork", "gotmpl" },
    build = ':lua require("go.install").update_all_sync()',
    config = function()
      require("go").setup({
        gofmt = "gofumpt", max_line_len = 120,
        lsp_cfg = false, lsp_gofumpt = true, lsp_on_attach = false,
        test_runner = "go", run_in_floaterm = true,
        dap_debug = true, dap_debug_keymap = false,
        diagnostic = { hdlr = true, underline = true, virtual_text = { space = 4, prefix = "●" },
          signs = true, update_in_insert = false },
      })
      local g = vim.api.nvim_create_augroup("GoGroup", { clear = true })
      vim.api.nvim_create_autocmd("BufWritePre", { group = g, pattern = "*.go",
        callback = function() require("go.format").goimports() end })
      vim.api.nvim_create_autocmd("CursorHold", { group = g, pattern = "*.go",
        callback = function() vim.diagnostic.open_float(nil, { focus = false, scope = "cursor" }) end })
    end },

  -- nvim-dap + delve
  { "mfussenegger/nvim-dap",
    dependencies = {
      { "leoluz/nvim-dap-go", ft = "go",
        config = function()
          require("dap-go").setup({ delve = { path = "dlv", initialize_timeout_sec = 20, port = "${port}" } })
        end },
      { "rcarriga/nvim-dap-ui", dependencies = { "nvim-neotest/nvim-nio" },
        config = function()
          local dap, dapui = require("dap"), require("dapui")
          dapui.setup()
          dap.listeners.after.event_initialized["dapui_config"]  = dapui.open
          dap.listeners.before.event_terminated["dapui_config"]  = dapui.close
          dap.listeners.before.event_exited["dapui_config"]      = dapui.close
        end },
    },
    keys = {
      { "<leader>db", function() require("dap").toggle_breakpoint() end, desc = "Breakpoint" },
      { "<leader>du", function() require("dapui").toggle() end,          desc = "DAP UI" },
      { "<leader>dt", function() require("dap-go").debug_test() end,     desc = "Debug test Go" },
    } },

  -- neotest + adaptador Go
  { "nvim-neotest/neotest",
    dependencies = { "nvim-neotest/nvim-nio", "nvim-lua/plenary.nvim",
      "nvim-treesitter/nvim-treesitter", "antoinemadec/FixCursorHold.nvim", "nvim-neotest/neotest-go" },
    ft = "go",
    config = function()
      require("neotest").setup({
        adapters = { require("neotest-go")({ args = { "-count=1", "-timeout=60s", "-race", "-cover" } }) },
        output = { open_on_run = true },
      })
    end },
}
`
}

func genPythonPlugin() string {
	return `-- lua/plugins/lang/python.lua
return {
  -- nvim-dap + debugpy para Python
  { "mfussenegger/nvim-dap",
    dependencies = {
      { "mfussenegger/nvim-dap-python",
        ft = "python",
        config = function()
          -- Usa o debugpy instalado via pip
          require("dap-python").setup("python")
        end },
      { "rcarriga/nvim-dap-ui", dependencies = { "nvim-neotest/nvim-nio" },
        config = function()
          local dap, dapui = require("dap"), require("dapui")
          dapui.setup()
          dap.listeners.after.event_initialized["dapui_config"]  = dapui.open
          dap.listeners.before.event_terminated["dapui_config"]  = dapui.close
          dap.listeners.before.event_exited["dapui_config"]      = dapui.close
        end },
    },
    keys = {
      { "<leader>db", function() require("dap").toggle_breakpoint() end, desc = "Breakpoint" },
      { "<leader>du", function() require("dapui").toggle() end,          desc = "DAP UI" },
      { "<leader>dt", function() require("dap-python").test_method() end, desc = "Debug test Python" },
    } },

  -- neotest + adaptador Python
  { "nvim-neotest/neotest",
    dependencies = { "nvim-neotest/nvim-nio", "nvim-lua/plenary.nvim",
      "nvim-treesitter/nvim-treesitter", "antoinemadec/FixCursorHold.nvim",
      "nvim-neotest/neotest-python" },
    ft = { "python" },
    config = function()
      require("neotest").setup({
        adapters = { require("neotest-python")({ dap = { justMyCode = false }, runner = "pytest" }) },
        output = { open_on_run = true },
      })
    end },

  -- venv selector (troca de ambiente virtual)
  { "linux-cultist/venv-selector.nvim",
    dependencies = { "neovim/nvim-lspconfig", "nvim-telescope/telescope.nvim" },
    ft = "python",
    opts = { auto_refresh = true },
    keys = { { "<leader>pv", "<cmd>VenvSelect<cr>", desc = "Python: Selecionar venv" } } },
}
`
}

func genTSPlugin() string {
	return `-- lua/plugins/lang/typescript.lua
return {
  -- TypeScript Utils (rename file + update imports, etc.)
  { "pmizio/typescript-tools.nvim",
    dependencies = { "nvim-lua/plenary.nvim", "neovim/nvim-lspconfig" },
    ft = { "typescript", "typescriptreact", "javascript", "javascriptreact" },
    opts = {
      settings = {
        tsserver_file_preferences = {
          includeInlayParameterNameHints = "all",
          includeInlayFunctionParameterTypeHints = true,
          includeInlayVariableTypeHints = true,
        },
      },
    },
    keys = {
      { "<leader>tsi", "<cmd>TSToolsOrganizeImports<cr>",   desc = "TS: Organizar imports" },
      { "<leader>tsr", "<cmd>TSToolsRenameFile<cr>",         desc = "TS: Renomear arquivo" },
      { "<leader>tsa", "<cmd>TSToolsAddMissingImports<cr>",  desc = "TS: Adicionar imports" },
      { "<leader>tsf", "<cmd>TSToolsFixAll<cr>",             desc = "TS: Fix all" },
    } },

  -- neotest + adaptador Vitest/Jest
  { "nvim-neotest/neotest",
    dependencies = { "nvim-neotest/nvim-nio", "nvim-lua/plenary.nvim",
      "nvim-treesitter/nvim-treesitter", "antoinemadec/FixCursorHold.nvim",
      "marilari88/neotest-vitest" },
    ft = { "typescript", "typescriptreact", "javascript", "javascriptreact" },
    config = function()
      require("neotest").setup({
        adapters = { require("neotest-vitest") },
        output = { open_on_run = true },
      })
    end },
}
`
}

func genRustPlugin() string {
	return `-- lua/plugins/lang/rust.lua
return {
  -- rustaceanvim: substituto moderno do rust-tools
  { "mrcjkb/rustaceanvim",
    version = "^4",
    ft = { "rust" },
    config = function()
      vim.g.rustaceanvim = {
        server = {
          on_attach = function(_, bufnr)
            local map = function(k, f, d) vim.keymap.set("n", k, f, { buffer = bufnr, desc = d }) end
            map("<leader>rr", function() vim.cmd.RustLsp("runnables") end,    "Rust: Runnables")
            map("<leader>rd", function() vim.cmd.RustLsp("debuggables") end,  "Rust: Debuggables")
            map("<leader>re", function() vim.cmd.RustLsp("expandMacro") end,  "Rust: Expand macro")
            map("<leader>rc", function() vim.cmd.RustLsp("openCargo") end,    "Rust: Open Cargo.toml")
            map("K",          function() vim.cmd.RustLsp({ "hover", "actions" }) end, "Rust: Hover")
          end,
          default_settings = {
            ["rust-analyzer"] = {
              checkOnSave = { command = "clippy" },
              cargo = { allFeatures = true },
              imports = { granularity = { group = "module" } },
            },
          },
        },
        dap = { autoload_configurations = true },
      }
    end },

  -- neotest + adaptador Rust (cargo nextest)
  { "nvim-neotest/neotest",
    dependencies = { "nvim-neotest/nvim-nio", "nvim-lua/plenary.nvim",
      "nvim-treesitter/nvim-treesitter", "antoinemadec/FixCursorHold.nvim",
      "rouge8/neotest-rust" },
    ft = "rust",
    config = function()
      require("neotest").setup({
        adapters = { require("neotest-rust") },
        output = { open_on_run = true },
      })
    end },
}
`
}

func genExtras() string {
	return `-- lua/plugins/extras.lua
return {
  { "windwp/nvim-autopairs", event = "InsertEnter", opts = { check_ts = true },
    config = function(_, opts)
      require("nvim-autopairs").setup(opts)
      require("cmp").event:on("confirm_done", require("nvim-autopairs.completion.cmp").on_confirm_done())
    end },
  { "numToStr/Comment.nvim", event = { "BufReadPost", "BufNewFile" }, opts = {} },
  { "kylechui/nvim-surround", event = "VeryLazy", opts = {} },
  { "akinsho/toggleterm.nvim", version = "*", keys = { "<leader>tt" },
    opts = { direction = "float", float_opts = { border = "curved" },
      shell = vim.fn.has("win32") == 1 and "pwsh" or vim.o.shell } },
  { "kdheepak/lazygit.nvim", dependencies = { "nvim-lua/plenary.nvim" },
    keys = { { "<leader>gg", "<cmd>LazyGit<cr>", desc = "LazyGit" } } },
  { "RRethy/vim-illuminate", event = { "BufReadPost", "BufNewFile" },
    opts = { delay = 200, providers = { "lsp", "treesitter" } },
    config = function(_, opts) require("illuminate").configure(opts) end },
  -- EditorConfig: respeita .editorconfig do projeto (tabs/spaces, indent_size)
  { "editorconfig/editorconfig-vim", event = { "BufReadPost", "BufNewFile" } },
}
`
}

// ─── Próximos passos ──────────────────────────────────────────────────────────

func printNextSteps(langs []Language) {
	header("Próximos Passos")

	langNames := make([]string, len(langs))
	for i, l := range langs {
		langNames[i] = l.Name
	}
	info("Linguagens configuradas: " + strings.Join(langNames, ", "))
	fmt.Println()

	steps := []string{
		"1. Instale uma Nerd Font: https://www.nerdfonts.com",
		"   Configure no terminal (Windows Terminal recomendado)",
		"",
		"2. Abra o Neovim (lazy.nvim instala tudo automaticamente):",
		"   nvim",
		"",
		"3. Dentro do Neovim, execute:",
		"   :MasonUpdate          ← instala/atualiza todos os LSPs",
		"   :TSUpdate             ← atualiza parsers Treesitter",
	}

	for _, lang := range langs {
		if lang.ID == "go" {
			steps = append(steps, "   :GoInstallBinaries    ← ferramentas Go extras")
		}
	}

	steps = append(steps, "",
		"4. Reinicie o Neovim. Tudo pronto!",
		"",
		"Para gerir perfis:",
		"  --list-profiles              ver todos os perfis",
		"  --switch=<nome>              trocar de perfil sem reinstalar",
		"  --lang=go,python             criar novo perfil com outras linguagens",
		"  --all                        perfil com todas as linguagens",
	)

	for _, s := range steps {
		if s == "" {
			fmt.Println()
		} else if strings.HasPrefix(s, "   ") {
			fmt.Printf("  %s%s%s\n", colorCyan, s, colorReset)
		} else {
			fmt.Printf("  %s%s%s\n", colorWhite, s, colorReset)
		}
	}
}

// ─── Main ─────────────────────────────────────────────────────────────────────

func main() {
	if runtime.GOOS != "windows" {
		fmt.Printf("\n%s  INFO: Rodando em %s — config gerada em ~/.config/nvim%s\n", colorYellow, runtime.GOOS, colorReset)
	}

	// Banner
	fmt.Printf("\n%s%s", colorBold, colorBlue)
	fmt.Println("  ███╗   ██╗███████╗ ██████╗ ██╗   ██╗██╗███╗   ███╗")
	fmt.Println("  ████╗  ██║██╔════╝██╔═══██╗██║   ██║██║████╗ ████║")
	fmt.Println("  ██╔██╗ ██║█████╗  ██║   ██║██║   ██║██║██╔████╔██║")
	fmt.Println("  ██║╚██╗██║██╔══╝  ██║   ██║╚██╗ ██╔╝██║██║╚██╔╝██║")
	fmt.Println("  ██║ ╚████║███████╗╚██████╔╝ ╚████╔╝ ██║██║ ╚═╝ ██║")
	fmt.Println("  ╚═╝  ╚═══╝╚══════╝ ╚═════╝   ╚═══╝  ╚═╝╚═╝     ╚═╝")
	fmt.Printf("%s  %sUniversal Dev Environment — Multi-language Neovim%s\n\n", colorReset, colorCyan, colorReset)

	args := os.Args[1:]

	if contains(args, "--help") || contains(args, "-h") {
		printHelp()
		return
	}

	// ── Comandos de gestão de perfis (não precisam de selecionar linguagens) ───

	if contains(args, "--list-profiles") {
		listProfiles()
		return
	}

	for _, f := range args {
		if strings.HasPrefix(f, "--switch=") {
			name := strings.TrimPrefix(f, "--switch=")
			header(fmt.Sprintf("Ativando Perfil: %s", name))
			if activateProfile(name) {
				fmt.Printf("\n  %s%sAbre o Neovim para que os plugins ajustem automaticamente.%s\n\n", colorBold, colorGreen, colorReset)
			}
			return
		}
		if strings.HasPrefix(f, "--delete-profile=") {
			name := strings.TrimPrefix(f, "--delete-profile=")
			header(fmt.Sprintf("Apagando Perfil: %s", name))
			deleteProfile(name)
			return
		}
	}

	// ── Fluxo normal de instalação ────────────────────────────────────────────

	skipChecks := contains(args, "--skip-checks")
	skipTools := contains(args, "--skip-tools")
	installDeps := contains(args, "--install-deps")
	onlyConfig := contains(args, "--only-config")

	// Nome do perfil: --profile-name=fullstack ou gerado automaticamente
	profileName := ""
	for _, f := range args {
		if strings.HasPrefix(f, "--profile-name=") {
			profileName = strings.TrimPrefix(f, "--profile-name=")
		}
	}

	// Selecionar linguagens
	langs := selectLanguages(args)
	fmt.Printf("\n  %sLinguagens selecionadas:%s ", colorGreen, colorReset)
	for _, l := range langs {
		fmt.Printf("%s%s%s ", colorCyan, l.Name, colorReset)
	}
	fmt.Println()

	// Gerar nome do perfil se não foi fornecido
	if profileName == "" {
		profileName = generateProfileName(langs)
	}
	info(fmt.Sprintf("Nome do perfil: %s%s%s", colorCyan, profileName, colorReset))

	if installDeps && !onlyConfig {
		installDepsWinget()
	}

	if !skipChecks && !onlyConfig {
		if ok := checkRequirements(langs); !ok {
			fmt.Printf("\n%s  Pré-requisitos em falta. Use --skip-checks para continuar mesmo assim.%s\n\n", colorYellow, colorReset)
			os.Exit(1)
		}
	}

	if !skipTools && !onlyConfig {
		installLangTools(langs)
	}

	generateConfigs(langs, profileName)
	printNextSteps(langs)

	fmt.Printf("\n  %s%s🎉  Instalação concluída! Perfil: %s%s%s\n\n",
		colorBold, colorGreen, colorCyan, profileName, colorReset)
}

func printHelp() {
	fmt.Printf("\n%sUso:%s nvim-universal-installer [opções]\n\n", colorBold, colorReset)

	fmt.Printf("%sInstalação:%s\n", colorBold, colorReset)
	installOpts := [][2]string{
		{"--lang=go,python,...", "Linguagens a configurar (sem prompt interativo)"},
		{"--all, --all-langs", "Todas as linguagens disponíveis de uma vez"},
		{"--profile-name=<nome>", "Nome personalizado para o perfil (ex: fullstack)"},
		{"--install-deps", "Instala dependências via winget (Neovim, git, rg, fd)"},
		{"--skip-checks", "Pula verificação de pré-requisitos"},
		{"--skip-tools", "Não instala ferramentas de linguagem (go install, pip, npm)"},
		{"--only-config", "Apenas gera ficheiros Neovim, sem instalar nada"},
	}
	for _, o := range installOpts {
		fmt.Printf("  %s%-26s%s %s\n", colorCyan, o[0], colorReset, o[1])
	}

	fmt.Printf("\n%sGestão de Perfis:%s\n", colorBold, colorReset)
	profileOpts := [][2]string{
		{"--list-profiles", "Lista todos os perfis e mostra o ativo"},
		{"--switch=<nome>", "Troca para um perfil existente (sem reinstalar)"},
		{"--delete-profile=<nome>", "Apaga um perfil guardado"},
	}
	for _, o := range profileOpts {
		fmt.Printf("  %s%-26s%s %s\n", colorCyan, o[0], colorReset, o[1])
	}

	fmt.Printf("\n%sLinguagens disponíveis:%s\n", colorBold, colorReset)
	for _, id := range allLanguageIDs() {
		l := allLanguages[id]
		fmt.Printf("  %s%-12s%s %s\n", colorYellow, id, colorReset, l.Name)
	}

	fmt.Printf("\n%sExemplos:%s\n", colorBold, colorReset)
	examples := []string{
		"nvim-universal-installer.exe --lang=go",
		"nvim-universal-installer.exe --lang=go,python --profile-name=backend",
		"nvim-universal-installer.exe --all",
		"nvim-universal-installer.exe --list-profiles",
		"nvim-universal-installer.exe --switch=go",
		"nvim-universal-installer.exe --only-config --lang=typescript,rust",
	}
	for _, e := range examples {
		fmt.Printf("  %s%s%s\n", colorGreen, e, colorReset)
	}
	fmt.Println()
}
