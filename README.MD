# Mars Rover

A simple Mars Rover simulation program.

## How to run

```bash
go run .
```

## Input format

1. First line: Plateau size (e.g., `5 5`)
2. For each rover:
   - Position: `x y direction` (e.g., `1 2 N`)
   - Commands: String of commands (e.g., `LMLMLMLMM`)

## Example

```
5 5
1 2 N
LMLMLMLMM
3 3 E
MMRMMRMRRM
```

Output:
```
1 3 N
5 1 E
```

## How to test
```bash
go test -v ./...
```

## Future Improvements
- I would definitely consider adding fuzz testing to discover edge cases and improve robustness. Alsdo, benchmarking the tests.
- Code Quality  & architecture: such as error handling, Inout validation.
- Support configuration and Logging.
- Support multiple rovers running concurrently and ability to detect possible colission.