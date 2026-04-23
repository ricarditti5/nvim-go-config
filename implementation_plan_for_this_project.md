# Sistema de Perfis para o Neovim Universal Installer

## Problema

Atualmente, quando o installer é executado, ele faz um backup com timestamp (`nvim.bak_20260423_150405`) e gera a nova configuração por cima. Isso significa que:
- Não há como **voltar facilmente** a uma configuração anterior
- Cada execução cria um backup "descartável" sem nome significativo
- Não há como **alternar** entre configurações de Go e Python, por exemplo

## Solução Proposta: Sistema de Perfis

Criar um diretório de perfis em `%LOCALAPPDATA%\nvim-profiles\` (ou `~/.config/nvim-profiles/` em Linux/Mac) que armazena cada configuração como um **perfil nomeado**. O fluxo será:

```
nvim-profiles/
├── profiles.json          ← metadata (perfil ativo, lista de perfis)
├── go/                    ← config completa para Go
│   ├── init.lua
│   ├── lua/...
├── go_python/             ← config para Go + Python
│   ├── init.lua
│   ├── lua/...
├── typescript_rust/       ← config para TypeScript + Rust
│   ├── init.lua
│   ├── lua/...
```

### Fluxo de Execução

```mermaid
flowchart TD
    A[Utilizador executa o installer] --> B{Já existe config nvim ativa?}
    B -->|Sim| C[Verificar se é um perfil conhecido]
    C --> D[Guardar config atual no perfil correspondente]
    B -->|Não| E[Continuar normalmente]
    D --> E
    E --> F[Gerar nova config para as linguagens selecionadas]
    F --> G[Guardar cópia no perfil novo]
    G --> H[Aplicar config ao nvim dir ativo]
    H --> I[Atualizar profiles.json com perfil ativo]
```

### Novas Flags CLI

| Flag | Descrição |
|------|-----------|
| `--list-profiles` | Lista todos os perfis guardados e mostra o ativo |
| `--switch=<perfil>` | Troca para um perfil existente sem reinstalar |
| `--profile-name=<nome>` | Dá um nome personalizado ao perfil (em vez do automático) |
| `--delete-profile=<nome>` | Apaga um perfil guardado |

### Exemplo de Uso

```bash
# Primeira vez: instala para Go (cria perfil "go")
nvim-universal-installer.exe --lang=go

# Depois: quer experimentar Python (guarda Go, cria "python")
nvim-universal-installer.exe --lang=python

# Mais tarde: voltar ao Go sem reinstalar
nvim-universal-installer.exe --switch=go

# Ver todos os perfis
nvim-universal-installer.exe --list-profiles

# Instalar para Go+Python juntos
nvim-universal-installer.exe --lang=go,python --profile-name=fullstack
```

## Proposed Changes

### [MODIFY] [nvim-universal-installer-source.go](file:///c:/Users/ricar/Documents/Programação/nvim-go-config/nvim-universal-installer-source.go)

#### 1. Novo diretório de perfis — `profilesDir()`

Nova função que retorna o caminho base dos perfis:
- **Windows**: `%LOCALAPPDATA%\nvim-profiles\`
- **Linux/Mac**: `~/.config/nvim-profiles/`

#### 2. Estrutura `ProfileMeta` e `ProfilesConfig`

```go
type ProfileMeta struct {
    Name      string   `json:"name"`       // nome do perfil ("go", "go_python", etc.)
    Languages []string `json:"languages"`  // IDs das linguagens
    CreatedAt string   `json:"created_at"` // timestamp de criação
    UpdatedAt string   `json:"updated_at"` // última atualização
}

type ProfilesConfig struct {
    ActiveProfile string        `json:"active_profile"` // perfil atualmente ativo
    Profiles      []ProfileMeta `json:"profiles"`       // lista de todos os perfis
}
```

#### 3. Funções de gestão de perfis

| Função | Descrição |
|--------|-----------|
| `profilesDir()` | Retorna o diretório base dos perfis |
| `loadProfilesConfig()` | Carrega `profiles.json` |
| `saveProfilesConfig()` | Salva `profiles.json` |
| `generateProfileName(langs)` | Gera nome automático (ex: "go_python") |
| `saveCurrentAsProfile()` | Copia a config nvim atual para o perfil ativo |
| `activateProfile(name)` | Copia um perfil guardado para o nvim dir |
| `listProfiles()` | Mostra todos os perfis com o ativo marcado |
| `deleteProfile(name)` | Remove um perfil |

#### 4. Modificação da função `generateConfigs()`

**Antes** (backup simples):
```go
backup := configDir + ".bak_" + time.Now().Format("20060102_150405")
os.Rename(configDir, backup)
```

**Depois** (sistema de perfis):
```go
// 1. Verificar perfil ativo atual
cfg := loadProfilesConfig()
if cfg.ActiveProfile != "" {
    saveCurrentAsProfile(cfg.ActiveProfile)
}

// 2. Gerar nova config
// ... (código existente) ...

// 3. Guardar também no perfil novo
profileName := generateProfileName(langs)
saveToProfile(profileName, configDir)

// 4. Atualizar metadata
cfg.ActiveProfile = profileName
saveProfilesConfig(cfg)
```

#### 5. Modificação do `main()`

Adicionar parsing das novas flags (`--list-profiles`, `--switch=`, `--delete-profile=`, `--profile-name=`) e os fluxos correspondentes.

#### 6. Adicionar `encoding/json` aos imports

Necessário para serializar/deserializar `profiles.json`.

---

### [MODIFY] [README.md](file:///c:/Users/ricar/Documents/Programação/nvim-go-config/README.md)

Adicionar secção sobre o sistema de perfis:
- Como funciona
- Exemplos de uso das novas flags
- Estrutura de diretórios

## Open Questions

> [!IMPORTANT]
> **Nome do perfil automático vs. manual**: O nome automático será gerado pela concatenação dos IDs das linguagens ordenadas (ex: `go_python_typescript`). Queres manter este comportamento ou preferes que peça sempre o nome?

> [!IMPORTANT]
> **Dados do Lazy.nvim / Mason**: Os dados de plugins instalados ficam em `%LOCALAPPDATA%\nvim-data\` e são **partilhados** entre perfis. Isso significa que ao trocar de perfil, os plugins vão ser reinstalados/removidos automaticamente na próxima abertura do Neovim. Isto é o comportamento desejado, certo? (Alternativa seria ter `nvim-data` separado por perfil, mas seria muito pesado em disco.)

## Verification Plan

### Automated Tests
```bash
# Compilar
go build -o nvim-universal-installer.exe nvim-universal-installer-source.go

# Testar criação de perfil Go
nvim-universal-installer.exe --lang=go --only-config --skip-checks

# Testar troca para Python
nvim-universal-installer.exe --lang=python --only-config --skip-checks

# Listar perfis
nvim-universal-installer.exe --list-profiles

# Voltar ao Go
nvim-universal-installer.exe --switch=go

# Verificar que os ficheiros estão corretos
dir %LOCALAPPDATA%\nvim-profiles\
dir %LOCALAPPDATA%\nvim\
```

### Manual Verification
- Abrir Neovim após cada troca de perfil e verificar que os plugins carregam corretamente
- Confirmar que o `profiles.json` reflete o estado correto
