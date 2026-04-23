# Universal Neovim Environment Installer 🚀

This project is a complete installer for your custom Neovim environment, supporting multiple languages. It not only generates the configuration files but also sets up the necessary tools to give you a professional, blazingly fast IDE experience in the terminal.

The setup delivers **LSP (Autocomplete and Errors)**, **Auto-formatting**, **Test Execution**, **Debugging (DAP)**, and **Advanced Search**, maintaining Neovim's absurd speed (on-demand loading via *Lazy Loading*).

## 🌍 Supported Languages Out of the Box
- **Go**
- **Python**
- **TypeScript / JavaScript**
- **Rust**
- **C / C++**
- **Java / Kotlin**
- **C# / .NET**
- **Lua**

---

## 🛠️ Part 1: Foolproof Installation

### 1. Basic Prerequisites
Before running the installer, ensure you have on your machine (preferably installed via `winget` or `choco`):
- **Neovim** (version 0.10.0 or higher).
- **Git** (mandatory to download plugins).
- Search tools: **ripgrep** (`rg`) and **fd**.
- Compiler: **make** (GNU Make) and optionally **CMake**.
- Font: Install and activate a **Nerd Font** in your Windows Terminal (recommended: FiraCode Nerd Font or JetBrainsMono Nerd Font).

*Note: You must also have the base language tools installed for the languages you select (e.g., Go >= 1.21, Python 3.8+, Node.js 18+).*

### 2. Generating the Configurations

> [!NOTE]  
> **No Conflicts with Old Configs!**  
> Every time you run the installer, it automatically creates a timestamped **backup** of your existing `%LOCALAPPDATA%\nvim` folder (e.g., `nvim.bak_20260423_150405`). This means you can freely test different language setups or switch back to an older configuration at any time without losing your work.

1. Clone or download this folder.
2. In your terminal, inside the project folder, run the installer:
   ```powershell
   go run nvim-universal-installer-source.go
   # Or run directly the compiled version: .\nvim-universal-installer.exe
   ```
3. The installer will present an **interactive menu**. You can choose one or multiple languages (e.g., type `1 3` to install Go and TypeScript, or `all` to install everything). 

#### Fast-Track Commands
You can bypass the interactive menu using flags:
```powershell
.\nvim-universal-installer.exe --lang=go,python
.\nvim-universal-installer.exe --all-langs
.\nvim-universal-installer.exe --install-deps  # Tries to install Neovim, Git, rg, fd via winget
```

### 3. The First Opening (VERY IMPORTANT!)
Neovim has been configured to be super fast. It only loads heavy tools when you really need them. Therefore, **the first opening must be done directly on a source file of your chosen language**:

1. In the terminal, navigate to any of your project folders and type:
   ```powershell
   nvim main.go   # (or main.py, index.ts, etc.)
   ```
2. When opening a supported file, Neovim will "wake up" the plugins and download things in the background.
3. To ensure everything downloaded correctly, press `Esc` and run the 2 magic commands:
   - **`:Mason`** → Opens the panel. See if the language servers (e.g., `gopls`, `pyright`, `ts_ls`) have a green "✓" (indicating success). Press `q` to exit.
   - **`:TSUpdate`** → Updates syntax highlighting colors for all languages.

Done! Close Neovim (`Ctrl+Q`) and it's 100% ready for professional use.

---

## ⚔️ Part 2: Neovim Survival Guide

Forget the mouse. In Neovim, your fingers don't leave the keyboard.

### Basic Modes
- **Normal Mode:** Where you spend most of your time. Used for reading, navigating, and triggering shortcuts. You always return here by pressing **`Esc`**.
- **Insert Mode:** Used only to type code. To enter it, press **`i`** (notice that `-- INSERT --` will appear in the footer).
- **Command Mode:** Used to execute system commands. Press **`:`** in Normal Mode, and the cursor will move to the bottom footer.

### Your Exclusive Shortcuts (Configured for you)
We've set the **`Space`** key as your main shortcut button (Leader). Additionally, we've added classic shortcuts you're already used to:

| Action | Shortcut | Where it works |
|---|---|---|
| **Save File** | `Ctrl + S` | In any mode |
| **Close Window** | `Ctrl + Q` | In any mode |
| **Return to Normal Mode** | `Esc` | Insert Mode / Screens |
| **File Browser** | `Space` then `e` | Normal Mode |
| **Search File by Name** | `Space` then `f` `f` | Normal Mode |
| **Search Word in Project** | `Space` then `f` `g` | Normal Mode |
| **Make Commits (LazyGit)** | `Space` then `g` `g` | Normal Mode |

### Language Features in Daily Use
- **Autocomplete:** Appears on its own when you are in Insert Mode. If it doesn't, force it with `Ctrl + Space`. Navigate with `Tab` or arrows, and confirm with `Enter`.
- **Go to Definition:** Place the cursor on a function/variable and press **`g` `d`**.
- **Read Documentation:** Place the cursor on the function and press **`K`** (capital K).
- **Run Test for that function:** Press `Space` `t` `n` (Next test) or `Space` `t` `f` (File tests). *(If you use Go, `Space` `g` `t` is also available).*
- **Debug:** Set a Breakpoint with `Space` `d` `b` and start debugging with `F5`. Toggle the UI with `Space` `d` `u`.

---

## 🚨 Part 3: Troubleshooting

If something goes wrong, the answer is probably here. These are the most common problems you might face and how to solve them in 10 seconds:

#### 1. Error: `Not an editor command: TSUpdate`
**Reason:** You opened an empty Neovim (`[No Name]`). Thanks to *Lazy Loading*, heavy plugins are turned off.
**Solution:** Close Neovim (`Ctrl+Q`). Open it again passing a file: `nvim file.go`. Now the plugins will wake up, and the commands will exist.

#### 2. Error: `E21: Cannot make changes, 'modifiable' is off` when trying to type
**Reason:** You tried to type (enter Insert Mode) inside a small window meant only to show warnings (e.g., *Lualine Notices*). 
**Solution:** You cannot edit these windows. Press `Esc` to return to Normal Mode and then press **`q`** or `Ctrl+Q` to close this warning window.

#### 3. Red Error on Opening: `Failed to connect to github.com port 443 (Timeout)`
**Reason:** Your internet had a slight hiccup or GitHub was unstable at the moment Neovim tried to download a plugin.
**Solution:** Press `Esc`, type `:Lazy` and press Enter. When the plugins screen opens, press the capital letter **`S`** to force a Sync.

#### 4. Where is my old configuration?
**Solution:** If you just installed a new setup and want your old one back, check the `%LOCALAPPDATA%` directory on Windows. You will find your current config in `%LOCALAPPDATA%\nvim` and your old configs in folders like `%LOCALAPPDATA%\nvim.bak_20260423_150405`. Simply rename the folders to restore the backup!

---
*Created with hatred for heavy editors and love for extreme productivity!*
