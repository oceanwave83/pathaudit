# pathaudit

`pathaudit` is a small command-line tool that inspects a `PATH`-style list of
directories. It reports duplicate, missing, non-directory, inaccessible, and
empty entries, and can print a cleaned version of the list.

## Build

```sh
go build -o pathaudit .
```

## Usage

Audit the current `PATH`:

```sh
./pathaudit
```

Audit an explicit value:

```sh
./pathaudit --path "/usr/local/bin:/usr/bin:/bin"
```

Print machine-readable JSON:

```sh
./pathaudit --json
```

Print only a cleaned `PATH`:

```sh
./pathaudit --clean
```

Keep invalid entries while removing duplicates:

```sh
./pathaudit --clean --keep-invalid
```

Fail with exit status 1 when issues are found:

```sh
./pathaudit --strict
```

Suppress the default report, which is useful with `--strict` in scripts:

```sh
./pathaudit --quiet --strict
```

## Example output

```text
PATH audit: 4 entries, 2 issues

  1. /usr/local/bin                    ok
  2. /usr/bin                          ok
  3. /usr/bin                          duplicate: duplicate of entry 2
  4. /does/not/exist                   missing: path does not exist

Cleaned PATH:
/usr/local/bin:/usr/bin
```

## Notes

- Empty entries are treated as issues because they resolve to the current
  directory. They are also treated as the current directory (`.`) when
  detecting duplicates.
- With `--keep-invalid`, empty entries are retained as `.`.
- `--clean` removes duplicates. If an earlier occurrence is skipped, such as
  an empty or invalid entry without `--keep-invalid`, the first retained
  occurrence is kept instead.
- Use `--separator` for platforms or inputs that use a different list
  separator.
- A directory is considered accessible only when it can be opened, read, and
  searched. On Unix-like systems, this includes execute permission.
