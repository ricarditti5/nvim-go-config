# Neovim Environment for Go (Windows) 🐹🚀

This project is a complete installer and a survival manual for your Go-focused Neovim environment. It not only generates the configuration files but also teaches you how to use the editor and solve common problems.

The setup delivers **LSP (Autocomplete and Errors)**, **Auto-formatting**, **Test Execution**, **Debugging (DAP)**, and **Advanced Search**, maintaining Neovim's absurd speed (on-demand loading via *Lazy Loading*).

---

## 🛠️ Part 1: Foolproof Installation

### 1. Basic Prerequisites
Before running the installer, ensure you have on your machine (preferably installed via `winget` or `choco`):
- **Go** installed and configured in your PATH.
- **Neovim** (version 0.10.0 or higher).
- **Git** (mandatory to download plugins).
- Search tools: **ripgrep** (`rg`) and **fd**.
- Compiler: **make** (GNU Make) and optionally **CMake**.
- Font: Install and activate a **Nerd Font** in your Windows Terminal (recommended: FiraCode Nerd Font or JetBrainsMono Nerd Font).

### 2. Generating the Configurations
1. Clone or download this folder.
2. In your terminal, inside the project folder, run the installer:
   ```powershell
   go run .
   # Or run directly: .\nvim-go-installer.exe
   ```
3. The installer will check the prerequisites, download basic Go tools, create a backup of your old configuration, and install our bulletproof configuration in `%LOCALAPPDATA%\nvim`.

### 3. The First Opening (VERY IMPORTANT!)
Neovim has been configured to be super fast. It only loads heavy tools when you really need them. Therefore, **the first opening must be done directly on a Go file**:

1. In the terminal, navigate to any of your Go project folders and type:
   ```powershell
   nvim main.go
   ```
2. When opening a `.go` file, Neovim will "wake up" the plugins and download things in the background.
3. To ensure everything downloaded correctly, press `Esc` and run the 3 magic commands:
   - **`:Mason`** → Opens the panel. See if `gopls` and others have a green "✓" (indicating success). Press `q` to exit.
   - **`:TSUpdate`** → Updates syntax highlighting colors for all languages.
   - **`:GoInstallBinaries`** → Downloads extra formatting and testing tools for Go.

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

### Go Features in Daily Use
- **Autocomplete:** Appears on its own when you are in Insert Mode. If it doesn't, force it with `Ctrl + Space`. Navigate with `Tab` or arrows, and confirm with `Enter`.
- **Go to Definition:** Place the cursor on a function/variable and press **`g` `d`**.
- **Read Documentation:** Place the cursor on the function and press **`K`** (capital K).
- **Run Test for that function:** Press `Space` `g` `t`.
- **Debug:** Set a Breakpoint with `Space` `d` `b` and start debugging with `F5`.

---

## 🚨 Part 3: Troubleshooting

If something goes wrong, the answer is probably here. These are the most common problems you might face and how to solve them in 10 seconds:

#### 1. Error: `Not an editor command: TSUpdate` or `GoInstallBinaries`
**Reason:** You opened an empty Neovim (`[No Name]`). Thanks to *Lazy Loading*, heavy plugins are turned off.
**Solution:** Close Neovim (`Ctrl+Q`). Open it again passing a file: `nvim file.go`. Now the plugins will wake up, and the commands will exist.

#### 2. Error: `E21: Cannot make changes, 'modifiable' is off` when trying to type
**Reason:** You tried to type (enter Insert Mode) inside a small window meant only to show warnings (e.g., *Lualine Notices*). 
**Solution:** You cannot edit these windows. Press `Esc` to return to Normal Mode and then press **`q`** or `Ctrl+Q` to close this warning window.

#### 3. Error: `Not an editor command: Manson` (or typed a command and it appeared in the code)
**Reason:** If the text `:Manson` or `:TSUpdate` appeared in the middle of your code, you tried to run the command while in Insert Mode. If you ran the command at the bottom and got error `E492`, you typed the name wrong.
**Solution:** Always press `Esc` first to go to Normal Mode. Then press `:` to go to the footer. Type the EXACT command (e.g., `Mason`, without the letter N in the middle) and press Enter. Remember: Neovim is case-sensitive!

#### 4. Red Error on Opening: `Failed to connect to github.com port 443 (Timeout)`
**Reason:** Your internet had a slight hiccup or GitHub was unstable at the moment Neovim tried to download a plugin.
**Solution:** It's very easy. Press `Esc`, type `:Lazy` and press Enter. When the plugins screen opens, press the capital letter **`S`** to force a Sync. It will try to download again. You can repeat until everything is green.

#### 5. Error on opening: `module 'nvim-treesitter.configs' not found`
**Reason:** Result of a connection that dropped during the download. Neovim thinks the plugin was installed because the folder exists, but it is empty/corrupted inside. The Sync button doesn't work here.
**Solution:** 
1. Close Neovim completely.
2. Open your terminal (PowerShell) and run the command to delete the corrupted folder: 
   `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\nvim-data\lazy\nvim-treesitter" -ErrorAction SilentlyContinue`
3. Open Neovim again, and it will download the folder from scratch cleanly.

#### 6. Yellow Message: `The require('lspconfig') "framework" is deprecated`
**Reason:** It's just a friendly warning from the plugin creators letting you know that in future versions of Neovim they will change how their internal code works.
**Solution:** Absolutely nothing. It's not an error, just ignore it!

#### 7. Red Error on Saving: `attempt to call field '_str_utfindex_enc'`
**Reason:** The third-party plugin `lsp-inlayhints.nvim` does not work on Neovim v0.10+.
**Solution:** This problem has already been **fixed** in the current installer (the useless plugin was removed). If the problem resurfaces, simply update your code with the latest `nvim-go-installer.exe`.

---
*Created with hatred for heavy editors and love for extreme productivity!*
