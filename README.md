> [!NOTE]
> **Send changes as a pull request on GitHub.** We review and merge on Flokicoin's own git server, and a member brings
> your pull request there for you, with your name on it. How it works: [CONTRIBUTING.md](CONTRIBUTING.md).
> To clone it: `git clone https://github.com/flokiorg/tWallet`

# tWallet

tWallet is a terminal UI wallet for Flokicoin focused on speed, clarity, and self-custody.

Learn more: https://docs.flokicoin.org/wallets/twallet

## Reporting Issues

If you encounter a bug, please use the [bug report form](https://github.com/flokiorg/tWallet/issues/new/choose). We read every report, but we can't answer there.

When reporting a bug, please include:
1.  A clear description of the issue.
2.  The output of `twallet --version`.
3.  Any relevant logs from your data directory.

## Data Locations

tWallet stores its data (configuration, wallet database, and logs) in the following default locations:

| OS | Path |
|---|---|
| **Linux** | `~/.flnd/` |
| **macOS** | `~/Library/Application Support/Flnd/` |
| **Windows** | `%LOCALAPPDATA%\Flnd\` |

### Logs

*   `twallet.log`: General application UI logs.
*   `crash.log`: If the application crashes or panics, a stack trace is saved here.
*   `flnd.log`: Detailed logs from the underlying node (found in `logs/flokicoin/<network>/flnd.log`).
