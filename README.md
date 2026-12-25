# herrscher-backend-kit

What the [Herrscher](https://github.com/Herrscherd/herrscher) backends that drive
a coding agent CLI have in common. It is a library: it registers no plugin and
imports nothing but the standard library.

| Package | What it owns |
|---|---|
| `child` | The life of the CLI process: input, bounded output, kill of the whole process group. |
| `workspace` | The files written into a workspace, never through a link that leads out of it. |
| `prompt` | The memory fence and the attachment lines added to a message. |

The arguments of a CLI, the format of its output and the errors shown to a user
stay in the backend that drives it. A function enters the kit when at least two
backends need it for the same reason.

```sh
go get github.com/Herrscherd/herrscher-backend-kit
```

`scripts/check.sh` runs the checks of the `book` job.
