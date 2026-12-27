## lgr

`lgr` is a small utility to prettify your script's output.

## Passing environment variables to a command

Use one `--env KEY=VALUE` per variable before `--`. The child inherits the
current environment and the last assignment for a key wins.

```sh
lgr exec --env CLDR_CORE_DIR="./data" --env MODE=local -- go generate ./...
```

## License
Copyright (c) 2021 goliatone
Licensed under the MIT license.
