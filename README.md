# herrscher-backend-kit

What the [Herrscher](https://github.com/Herrscherd/herrscher) backends that drive
a coding agent CLI have in common. It is a library: it registers no plugin. Only
`health` imports a module, the contracts of Herrscher.

| Package | What it owns |
|---|---|
| `child` | The life of the CLI process: input, bounded output, kill of the whole process group. |
| `workspace` | The files written into a workspace, never through a link that leads out of it, and the command lines they hold. |
| `prompt` | The memory fence and the attachment lines added to a message. |
| `toolcall` | Which tool calls of a turn are followed, each once, under fixed bounds. |
| `health` | The reports that several backends share: connected, unreachable, command failed. |
| `assets` | One embedded folder served as the root of a file system. |

The arguments of a CLI, the format of its output and the errors shown to a user
stay in the backend that drives it. A function or a type enters the kit when at
least two backends need it for the same reason. A type also carries the methods
that only its own state can answer.

```sh
go get github.com/Herrscherd/herrscher-backend-kit
```

`scripts/check.sh` runs the checks of the `book` job.
