# Flutter Hot-Reload

A Go-based tool for hot-reloading Flutter applications during development.

## Build

To build the project, run:

```bash
go build -o flutter-hotreload
```

This will generate a binary named `flutter-hotreload` in the current directory.

### Build for Production

For an optimized production build with reduced binary size:

```bash
go build -ldflags="-s -w" -o flutter-hotreload
```

## Installation

### Install Globally

To install the tool globally and make it accessible from anywhere:

1. **Build the binary:**
   ```bash
   go build -o flutter-hotreload
   ```

2. **Create a bin directory in your home folder (if it doesn't exist):**
   ```bash
   mkdir -p ~/bin
   ```

3. **Move the binary to the bin directory:**
   ```bash
   mv flutter-hotreload ~/bin/
   ```

4. **Make the binary executable:**
   ```bash
   chmod +x ~/bin/flutter-hotreload
   ```

5. **Add the bin directory to your PATH:**

   For **zsh** (default on macOS), add to `~/.zshrc`:
   ```bash
   echo 'export PATH="$HOME/bin:$PATH"' >> ~/.zshrc
   ```

   Alternatively, you can add to `~/.zprofile`:
   ```bash
   echo 'export PATH="$HOME/bin:$PATH"' >> ~/.zprofile
   ```

   > **Note:** `~/.zshrc` is sourced for interactive shells, while `~/.zprofile` is sourced for login shells. For most users, `~/.zshrc` is recommended.

6. **Reload your shell configuration:**
   ```bash
   source ~/.zshrc
   # or
   source ~/.zprofile
   ```

### Alternative: Install Using Go Install

You can also install directly using Go:

```bash
go install
```

This will install the binary to `$GOPATH/bin` (or `$HOME/go/bin` by default). Make sure this directory is in your PATH:

```bash
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

## Setup Alias

To create a convenient alias `far` (Flutter Auto Reload) for running `flutter-hotreload`:

1. **Add the alias to your `~/.zshrc`:**
   ```bash
   echo 'alias far="flutter-hotreload"' >> ~/.zshrc
   ```

   Or add to `~/.zprofile`:
   ```bash
   echo 'alias far="flutter-hotreload"' >> ~/.zprofile
   ```

2. **Reload your shell configuration:**
   ```bash
   source ~/.zshrc
   # or
   source ~/.zprofile
   ```

3. **Now you can use the `far` command:**
   ```bash
   far
   ```

## Usage

After installation and setup, you can run the tool using either:

```bash
flutter-hotreload
```

Or using the alias:

```bash
far
```

### Interactive Key Commands

While `flutter-hotreload` is running, you can use the following interactive commands:

| Key | Command | Description |
|-----|---------|-------------|
| `r` | Hot reload | 🔥🔥🔥 Manually trigger a hot reload |
| `R` | Hot restart | Restart the Flutter application |
| `h` | Help | List all available interactive commands |
| `d` | Detach | Terminate `flutter-hotreload` but leave the application running |
| `c` | Clear screen | Clear the terminal screen |
| `q` | Quit | Terminate the application on the device |

**How to use:** Type the command character and press **Enter**. For example, to manually trigger a hot reload, type `r` and press Enter.

These commands work just like the default `flutter run` commands, allowing you to manually control your Flutter application while the tool automatically watches for file changes.

**Note:** The tool will automatically trigger hot reload when it detects changes to `.dart` files in the `lib/` directory, but you can also manually trigger reloads using the `r` key.


## Uninstall

To remove the globally installed tool:

```bash
rm ~/bin/flutter-hotreload
```

And remove the PATH export and alias from your `~/.zshrc` or `~/.zprofile` file.
