# Linux Configuration

This directory is a placeholder to explain the configuration philosophy on Linux.
No source files are needed here.

ExShell respects the XDG Base Directory Specification, which is both sexy and correct.
It will store its configuration files in:
`$XDG_CONFIG_HOME/exshell`

If `$XDG_CONFIG_HOME` is not set, it will default to:
`~/.config/exshell`

This keeps the user's home directory tidy and follows modern Linux conventions.
