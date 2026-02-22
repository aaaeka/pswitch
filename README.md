# pswitch

This is a very simple go program to cd to a selected directory
from a TUI.

Place directories in `~/.config/pswitch/directories` and then they
will appear in the app. 

## Build

```sh
go build
```

## cd scripts

Since the app is a parent process of the shell, it can't change
the shell's directory. To fix this a shell script is needed.

Put this in your `.bashrc` (or whatever shell your using):

```sh
pcd() {
  local dir
  # Replace this with where the exec lives
  dir="$(pswitch)" || return
  [ -n "$dir" ] && [ -d "$dir" ] && cd "$dir"
}
```

now you can run pswitch by typing `pcd`.
